package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

// GeminiContent represents a single message turn in the Gemini generateContent conversation.
type GeminiContent struct {
	Role  string       `json:"role"`
	Parts []GeminiPart `json:"parts"`
}

// GeminiPart represents text, a model functionCall, or a tool functionResponse.
type GeminiPart struct {
	Text             string                  `json:"text,omitempty"`
	FunctionCall     *GeminiFunctionCall     `json:"functionCall,omitempty"`
	FunctionResponse *GeminiFunctionResponse `json:"functionResponse,omitempty"`
}

type GeminiFunctionCall struct {
	Name string         `json:"name"`
	Args map[string]any `json:"args"`
}

type GeminiFunctionResponse struct {
	Name     string         `json:"name"`
	Response map[string]any `json:"response"`
}

type GeminiRequest struct {
	SystemInstruction *GeminiContent   `json:"systemInstruction,omitempty"`
	Contents          []GeminiContent  `json:"contents"`
	Tools             []map[string]any `json:"tools,omitempty"`
	GenerationConfig  map[string]any   `json:"generationConfig,omitempty"`
}

type GeminiResponse struct {
	Candidates []struct {
		Content GeminiContent `json:"content"`
	} `json:"candidates"`
	UsageMetadata struct {
		PromptTokenCount     int `json:"promptTokenCount"`
		CandidatesTokenCount int `json:"candidatesTokenCount"`
	} `json:"usageMetadata"`
}

// LLMClient abstracts the Gemini REST API so the Agent loop can be unit-tested deterministically.
type LLMClient interface {
	Generate(ctx context.Context, req GeminiRequest) (*GeminiResponse, error)
	ModelName() string
}

// GeminiHTTPClient calls the live Google Gemini generateContent REST API with Function Calling.
type GeminiHTTPClient struct {
	apiKey     string
	model      string
	httpClient *http.Client
}

func NewGeminiHTTPClient(apiKey, model string) *GeminiHTTPClient {
	if strings.TrimSpace(model) == "" {
		model = "gemini-2.5-flash"
	}
	return &GeminiHTTPClient{
		apiKey: strings.TrimSpace(apiKey),
		model:  strings.TrimSpace(model),
		httpClient: &http.Client{
			Timeout: 20 * time.Second,
		},
	}
}

func (c *GeminiHTTPClient) ModelName() string {
	return c.model
}

func (c *GeminiHTTPClient) Generate(ctx context.Context, req GeminiRequest) (*GeminiResponse, error) {
	if c.apiKey == "" {
		return nil, fmt.Errorf("GEMINI_API_KEY is not configured")
	}
	payload, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s", c.model, c.apiKey)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("gemini api returned status %d", resp.StatusCode)
	}

	var apiResp GeminiResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, fmt.Errorf("failed to decode gemini response: %w", err)
	}
	return &apiResp, nil
}

// OrderAgent orchestrates multi-turn Gemini Tool Calling with structured output validation and retries.
type OrderAgent struct {
	llm        LLMClient
	tools      *ToolExecutor
	maxTurns   int
	maxRetries int
}

// NewOrderAgent constructs an OrderAgent. If llm is nil, it creates a GeminiHTTPClient from env vars.
func NewOrderAgent(llm LLMClient, tools *ToolExecutor) *OrderAgent {
	if llm == nil {
		apiKey := strings.TrimSpace(os.Getenv("GEMINI_API_KEY"))
		model := strings.TrimSpace(os.Getenv("GEMINI_MODEL"))
		if apiKey != "" {
			llm = NewGeminiHTTPClient(apiKey, model)
		}
	}
	return &OrderAgent{
		llm:        llm,
		tools:      tools,
		maxTurns:   6,
		maxRetries: 2,
	}
}

// Enabled reports whether a live or injected LLM client is available.
func (a *OrderAgent) Enabled() bool {
	return a != nil && a.llm != nil && a.tools != nil
}

const agentSystemPrompt = `You are OrderPulse AI, an Enterprise Thai B2B Chat-to-Order Agent.
Your job is to convert unstructured Thai/English customer chat messages into a validated draft order using ONLY the provided database tools.

Strict workflow:
1. Call search_products(query) for each product mentioned in the customer's chat message to discover exact SKUs from the live catalog.
2. Call check_inventory(sku, quantity) for every matched product to verify real-time stock availability.
3. Call create_draft_order(...) with the verified SKUs, quantities, and extracted customer metadata (customer_name, customer_company, customer_phone, shipping_address, tax_id, needs_tax_invoice, notes).

Rules:
- NEVER invent or guess SKU codes. Always verify them via search_products first.
- NEVER invent or override unit prices; the database calculates all prices and VAT 7%.
- Convert Thai number words (e.g., "สองโหล" = 24, "ห้าเส้น" = 5) and Thai numerals accurately into integer quantities.
- After create_draft_order succeeds, you are done.`

// Run executes the multi-turn tool-calling loop and returns a validated DraftOrderOutput.
func (a *OrderAgent) Run(ctx context.Context, rawChatText string) (*AgentResult, error) {
	if !a.Enabled() {
		return nil, fmt.Errorf("order agent is not enabled (missing LLM client or tool executor)")
	}
	cleaned := strings.TrimSpace(rawChatText)
	if cleaned == "" {
		return nil, fmt.Errorf("raw chat text cannot be empty")
	}

	start := time.Now()
	result := &AgentResult{
		ToolCalls: make([]ToolCallTrace, 0),
		Engine:    fmt.Sprintf("OrderPulse Agent (%s · Tool Calling)", a.llm.ModelName()),
	}

	contents := []GeminiContent{
		{
			Role: "user",
			Parts: []GeminiPart{
				{Text: "Customer Chat Message:\n" + cleaned},
			},
		},
	}

	toolDefs := []map[string]any{
		{"functionDeclarations": a.tools.ToolDeclarations()},
	}
	sysInstr := &GeminiContent{
		Parts: []GeminiPart{{Text: agentSystemPrompt}},
	}

	var validatedDraft *DraftOrderOutput

	for turn := 1; turn <= a.maxTurns; turn++ {
		result.Turns = turn

		resp, err := a.llm.Generate(ctx, GeminiRequest{
			SystemInstruction: sysInstr,
			Contents:          contents,
			Tools:             toolDefs,
			GenerationConfig: map[string]any{
				"temperature": 0.1,
			},
		})
		if err != nil {
			result.LatencyMs = time.Since(start).Milliseconds()
			return result, fmt.Errorf("agent turn %d LLM error: %w", turn, err)
		}

		result.PromptTokens += resp.UsageMetadata.PromptTokenCount
		result.CandidateTokens += resp.UsageMetadata.CandidatesTokenCount

		if len(resp.Candidates) == 0 || len(resp.Candidates[0].Content.Parts) == 0 {
			if result.Retries < a.maxRetries {
				result.Retries++
				contents = append(contents, GeminiContent{
					Role:  "user",
					Parts: []GeminiPart{{Text: "Your previous response was empty. Please call search_products, check_inventory, and create_draft_order."}},
				})
				continue
			}
			result.LatencyMs = time.Since(start).Milliseconds()
			return result, fmt.Errorf("agent received empty response from LLM")
		}

		modelContent := resp.Candidates[0].Content
		if modelContent.Role == "" {
			modelContent.Role = "model"
		}
		contents = append(contents, modelContent)

		// Collect all function calls in this turn
		var fnCalls []*GeminiFunctionCall
		var textParts []string
		for _, part := range modelContent.Parts {
			if part.FunctionCall != nil {
				fnCalls = append(fnCalls, part.FunctionCall)
			}
			if strings.TrimSpace(part.Text) != "" {
				textParts = append(textParts, part.Text)
			}
		}

		if len(fnCalls) > 0 {
			responseParts := make([]GeminiPart, 0, len(fnCalls))
			for _, fc := range fnCalls {
				callStart := time.Now()
				toolOut, summary, draft, execErr := a.tools.Execute(fc.Name, fc.Args)
				dur := time.Since(callStart).Milliseconds()

				trace := ToolCallTrace{
					ToolName:   fc.Name,
					Args:       fc.Args,
					Success:    execErr == nil,
					Summary:    summary,
					DurationMs: dur,
				}
				if execErr != nil {
					trace.Summary = execErr.Error()
					toolOut = map[string]any{"error": execErr.Error()}
				}
				result.ToolCalls = append(result.ToolCalls, trace)

				if draft != nil {
					validatedDraft = draft
				}

				responseParts = append(responseParts, GeminiPart{
					FunctionResponse: &GeminiFunctionResponse{
						Name:     fc.Name,
						Response: toolOut,
					},
				})
			}

			// If create_draft_order succeeded and passed Go struct validation, we can finish immediately!
			if validatedDraft != nil {
				if err := validatedDraft.Validate(); err == nil {
					result.Draft = validatedDraft
					result.LatencyMs = time.Since(start).Milliseconds()
					return result, nil
				}
			}

			contents = append(contents, GeminiContent{
				Role:  "user",
				Parts: responseParts,
			})
			continue
		}

		// Model returned text instead of calling create_draft_order: try parsing JSON or ask it to retry via tool
		joined := strings.TrimSpace(strings.Join(textParts, "\n"))
		if parsed, ok := tryParseDraftFromText(joined, a.tools); ok {
			result.Draft = parsed
			result.LatencyMs = time.Since(start).Milliseconds()
			return result, nil
		}

		if result.Retries < a.maxRetries {
			result.Retries++
			contents = append(contents, GeminiContent{
				Role: "user",
				Parts: []GeminiPart{{
					Text: "You did not call create_draft_order with valid items yet. Please call search_products to verify SKUs and then call create_draft_order.",
				}},
			})
			continue
		}

		result.LatencyMs = time.Since(start).Milliseconds()
		return result, fmt.Errorf("agent failed to produce a validated draft order after %d turns", turn)
	}

	result.LatencyMs = time.Since(start).Milliseconds()
	return result, fmt.Errorf("agent reached max turns (%d) without completing draft order", a.maxTurns)
}

// tryParseDraftFromText handles the edge case where an LLM returns raw JSON text instead of calling create_draft_order.
func tryParseDraftFromText(text string, tools *ToolExecutor) (*DraftOrderOutput, bool) {
	cleaned := strings.TrimSpace(text)
	cleaned = strings.TrimPrefix(cleaned, "```json")
	cleaned = strings.TrimPrefix(cleaned, "```")
	cleaned = strings.TrimSuffix(cleaned, "```")
	cleaned = strings.TrimSpace(cleaned)
	if !strings.HasPrefix(cleaned, "{") {
		return nil, false
	}

	var args createDraftOrderArgs
	if err := json.Unmarshal([]byte(cleaned), &args); err != nil || len(args.Items) == 0 {
		return nil, false
	}
	draft, err := tools.CreateDraftOrder(args)
	if err != nil {
		return nil, false
	}
	return draft, true
}
