package agent

import (
	"fmt"
	"strings"
)

// DraftOrderItemInput represents a single line item passed to create_draft_order.
type DraftOrderItemInput struct {
	SKU             string  `json:"sku"`
	Quantity        int     `json:"quantity"`
	OriginalText    string  `json:"original_text"`
	MatchConfidence float64 `json:"match_confidence"`
	MatchReason     string  `json:"match_reason"`
}

// ValidatedDraftItem is a DB-verified line item produced by create_draft_order.
type ValidatedDraftItem struct {
	ProductID       uint    `json:"product_id"`
	SKU             string  `json:"sku"`
	ProductName     string  `json:"product_name"`
	Unit            string  `json:"unit"`
	UnitPrice       float64 `json:"unit_price"`
	RequestedQty    int     `json:"requested_qty"`
	AvailableStock  int     `json:"available_stock"`
	StockStatus     string  `json:"stock_status"` // IN_STOCK, INSUFFICIENT_STOCK, OUT_OF_STOCK
	LineTotal       float64 `json:"line_total"`
	OriginalText    string  `json:"original_text"`
	MatchConfidence float64 `json:"match_confidence"`
	MatchReason     string  `json:"match_reason"`
	SubstituteSKU   string  `json:"substitute_sku,omitempty"`
}

// DraftOrderOutput is the strict structured output schema produced by the Agent.
type DraftOrderOutput struct {
	CustomerID       string               `json:"customer_id,omitempty"`
	CustomerName     string               `json:"customer_name"`
	CustomerCompany  string               `json:"customer_company"`
	CustomerPhone    string               `json:"customer_phone"`
	ShippingAddress  string               `json:"shipping_address"`
	TaxID            string               `json:"tax_id"`
	NeedsTaxInvoice  bool                 `json:"needs_tax_invoice"`
	Notes            string               `json:"notes"`
	Items            []ValidatedDraftItem `json:"items"`
	UnmatchedItems   []string             `json:"unmatched_items,omitempty"`
	SubTotal         float64              `json:"sub_total"`
	VatAmount        float64              `json:"vat_amount"`
	GrandTotal       float64              `json:"grand_total"`
	HasStockWarnings bool                 `json:"has_stock_warnings"`
}

// Validate enforces strict structural and business integrity on the Agent's draft order.
func (d *DraftOrderOutput) Validate() error {
	if d == nil {
		return fmt.Errorf("draft order output is nil")
	}
	if len(d.Items) == 0 {
		return fmt.Errorf("draft order must contain at least one valid item")
	}
	for i, item := range d.Items {
		if strings.TrimSpace(item.SKU) == "" {
			return fmt.Errorf("item[%d] is missing SKU", i)
		}
		if item.RequestedQty <= 0 {
			return fmt.Errorf("item[%d] (%s) has invalid quantity %d", i, item.SKU, item.RequestedQty)
		}
		if item.UnitPrice < 0 {
			return fmt.Errorf("item[%d] (%s) has negative unit_price", i, item.SKU)
		}
		if item.MatchConfidence < 0 || item.MatchConfidence > 1 {
			return fmt.Errorf("item[%d] (%s) has out-of-range match_confidence %.2f", i, item.SKU, item.MatchConfidence)
		}
	}
	return nil
}

// ToolCallTrace records a single tool execution performed by the AI Agent.
type ToolCallTrace struct {
	ToolName   string         `json:"tool_name"`
	Args       map[string]any `json:"args"`
	Success    bool           `json:"success"`
	Summary    string         `json:"summary"`
	DurationMs int64          `json:"duration_ms"`
}

// AgentResult encapsulates the structured output and execution metadata of an Agent run.
type AgentResult struct {
	Draft           *DraftOrderOutput `json:"draft"`
	ToolCalls       []ToolCallTrace   `json:"tool_calls"`
	Engine          string            `json:"engine"`
	LatencyMs       int64             `json:"latency_ms"`
	Turns           int               `json:"turns"`
	Retries         int               `json:"retries"`
	PromptTokens    int               `json:"prompt_tokens"`
	CandidateTokens int               `json:"candidate_tokens"`
}
