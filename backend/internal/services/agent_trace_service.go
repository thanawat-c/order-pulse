package services

import (
	"encoding/json"
	"math"
	"strings"

	"github.com/thanawat-c/order-pulse/backend/internal/agent"
	"github.com/thanawat-c/order-pulse/backend/internal/models"
)

// Gemini 2.5 Flash reference pricing (USD per 1M tokens)
const (
	geminiInputCostPer1M  = 0.15
	geminiOutputCostPer1M = 0.60
)

// EstimateTokenCostUSD computes estimated LLM inference cost in USD.
func EstimateTokenCostUSD(promptTokens, candidateTokens int) float64 {
	cost := (float64(promptTokens)/1_000_000.0)*geminiInputCostPer1M +
		(float64(candidateTokens)/1_000_000.0)*geminiOutputCostPer1M
	return math.Round(cost*1_000_000) / 1_000_000
}

// AgentTraceSummary aggregates observability KPIs across recent Agent runs.
type AgentTraceSummary struct {
	TotalRuns      int64               `json:"total_runs"`
	SuccessCount   int64               `json:"success_count"`
	BlockedCount   int64               `json:"blocked_count"`
	FallbackCount  int64               `json:"fallback_count"`
	AvgLatencyMs   float64             `json:"avg_latency_ms"`
	TotalTokens    int64               `json:"total_tokens"`
	TotalCostUSD   float64             `json:"total_cost_usd"`
	RecentTraces   []models.AgentTrace `json:"traces"`
}

func (s *OrderService) recordAgentTrace(
	rawPrompt string,
	engine string,
	status string,
	latencyMs int64,
	turns int,
	promptTokens int,
	candidateTokens int,
	extractedItems int,
	toolCalls []agent.ToolCallTrace,
	guardrail *agent.GuardrailReport,
) {
	if s.db == nil {
		return
	}

	toolJSON := "[]"
	if len(toolCalls) > 0 {
		if b, err := json.Marshal(toolCalls); err == nil {
			toolJSON = string(b)
		}
	}

	gStatus := "PASS"
	gFlags := ""
	if guardrail != nil {
		gStatus = string(guardrail.Status)
		gFlags = strings.Join(guardrail.Flags, ",")
	}

	trace := models.AgentTrace{
		UserPrompt:       strings.TrimSpace(rawPrompt),
		Engine:           engine,
		ToolCallsJSON:    toolJSON,
		ToolCallCount:    len(toolCalls),
		AgentTurns:       turns,
		LatencyMs:        latencyMs,
		PromptTokens:     promptTokens,
		CandidateTokens:  candidateTokens,
		EstimatedCostUSD: EstimateTokenCostUSD(promptTokens, candidateTokens),
		GuardrailStatus:  gStatus,
		GuardrailFlags:   gFlags,
		Status:           status,
		ExtractedItems:   extractedItems,
	}
	_ = s.db.Create(&trace).Error
}

// GetAgentTraces returns recent AI Agent execution traces and aggregated observability metrics.
func (s *OrderService) GetAgentTraces(limit int) (*AgentTraceSummary, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}

	var traces []models.AgentTrace
	if err := s.db.Order("created_at DESC, id DESC").Limit(limit).Find(&traces).Error; err != nil {
		return nil, err
	}

	summary := &AgentTraceSummary{
		RecentTraces: traces,
	}

	var totalRuns int64
	s.db.Model(&models.AgentTrace{}).Count(&totalRuns)
	summary.TotalRuns = totalRuns

	s.db.Model(&models.AgentTrace{}).Where("status = ?", "SUCCESS").Count(&summary.SuccessCount)
	s.db.Model(&models.AgentTrace{}).Where("status = ?", "BLOCKED").Count(&summary.BlockedCount)
	s.db.Model(&models.AgentTrace{}).Where("status = ?", "FALLBACK").Count(&summary.FallbackCount)

	var agg struct {
		AvgLatency  float64
		SumPrompt   int64
		SumCand     int64
		SumCostUSD  float64
	}
	s.db.Model(&models.AgentTrace{}).
		Select("COALESCE(AVG(latency_ms), 0) AS avg_latency, COALESCE(SUM(prompt_tokens), 0) AS sum_prompt, COALESCE(SUM(candidate_tokens), 0) AS sum_cand, COALESCE(SUM(estimated_cost_usd), 0) AS sum_cost_usd").
		Scan(&agg)

	summary.AvgLatencyMs = math.Round(agg.AvgLatency*100) / 100
	summary.TotalTokens = agg.SumPrompt + agg.SumCand
	summary.TotalCostUSD = math.Round(agg.SumCostUSD*1_000_000) / 1_000_000

	return summary, nil
}
