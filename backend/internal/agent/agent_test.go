package agent

import (
	"context"
	"errors"
	"testing"

	"github.com/glebarez/sqlite"
	"github.com/thanawat-c/order-pulse/backend/internal/models"
	"gorm.io/gorm"
)

func setupTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open in-memory sqlite: %v", err)
	}
	if err := db.AutoMigrate(&models.Product{}); err != nil {
		t.Fatalf("failed to migrate product model: %v", err)
	}

	seed := []models.Product{
		{
			SKU:       "NET-CAT6-10M",
			Name:      "สายแลน UTP Cat6 ยาว 10 เมตร",
			Category:  "Network & Cabling",
			Unit:      "เส้น",
			UnitPrice: 185.00,
			Stock:     40,
			MinStock:  10,
			Aliases:   "สายแลน,cat6,สาย lan,10m",
		},
		{
			SKU:           "OFC-A4-80G-BOX",
			Name:          "กระดาษถ่ายเอกสาร Double A A4 80 แกรม (ยกลัง 5 รีม)",
			Category:      "Office Supplies",
			Unit:          "กล่อง",
			UnitPrice:     625.00,
			Stock:         0,
			MinStock:      10,
			SubstituteSKU: "OFC-A4-IDEA-BOX",
			Aliases:       "กระดาษ a4,double a,ดับเบิ้ลเอ",
		},
		{
			SKU:       "OFC-A4-IDEA-BOX",
			Name:      "กระดาษถ่ายเอกสาร Idea Work A4 80 แกรม (ยกลัง 5 รีม)",
			Category:  "Office Supplies",
			Unit:      "กล่อง",
			UnitPrice: 590.00,
			Stock:     34,
			MinStock:  10,
			Aliases:   "กระดาษ a4,idea work,ไอเดีย",
		},
	}
	for _, p := range seed {
		if err := db.Create(&p).Error; err != nil {
			t.Fatalf("failed to seed product %s: %v", p.SKU, err)
		}
	}
	return db
}

type mockLLM struct {
	responses []*GeminiResponse
	errs      []error
	idx       int
}

func (m *mockLLM) ModelName() string { return "gemini-2.5-flash-mock" }

func (m *mockLLM) Generate(_ context.Context, _ GeminiRequest) (*GeminiResponse, error) {
	i := m.idx
	m.idx++
	if i < len(m.errs) && m.errs[i] != nil {
		return nil, m.errs[i]
	}
	if i < len(m.responses) {
		return m.responses[i], nil
	}
	return nil, errors.New("unexpected extra LLM call")
}

func TestToolExecutor_SearchProducts(t *testing.T) {
	db := setupTestDB(t)
	exec := NewToolExecutor(db)

	results, err := exec.SearchProducts("สายแลน")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 1 || results[0].SKU != "NET-CAT6-10M" {
		t.Fatalf("expected NET-CAT6-10M, got %+v", results)
	}
}

func TestToolExecutor_CheckInventory_StatusesAndSubstitute(t *testing.T) {
	db := setupTestDB(t)
	exec := NewToolExecutor(db)

	// 1. IN_STOCK
	res, err := exec.CheckInventory("NET-CAT6-10M", 5)
	if err != nil || !res.Found || res.StockStatus != "IN_STOCK" {
		t.Fatalf("expected IN_STOCK, got %+v (err=%v)", res, err)
	}

	// 2. OUT_OF_STOCK with substitute recommendation
	resOut, err := exec.CheckInventory("OFC-A4-80G-BOX", 3)
	if err != nil || !resOut.Found || resOut.StockStatus != "OUT_OF_STOCK" {
		t.Fatalf("expected OUT_OF_STOCK, got %+v (err=%v)", resOut, err)
	}
	if resOut.SubstituteProduct == nil || resOut.SubstituteProduct.SKU != "OFC-A4-IDEA-BOX" {
		t.Fatalf("expected substitute OFC-A4-IDEA-BOX, got %+v", resOut.SubstituteProduct)
	}

	// 3. NOT_FOUND
	resMissing, err := exec.CheckInventory("UNKNOWN-SKU", 1)
	if err != nil || resMissing.Found || resMissing.StockStatus != "NOT_FOUND" {
		t.Fatalf("expected NOT_FOUND, got %+v (err=%v)", resMissing, err)
	}
}

func TestToolExecutor_CreateDraftOrder_EnforcesDBPricesAndVAT(t *testing.T) {
	db := setupTestDB(t)
	exec := NewToolExecutor(db)

	draft, err := exec.CreateDraftOrder(createDraftOrderArgs{
		CustomerID:      "LINE-U12345",
		CustomerName:    "คุณสมชาย",
		NeedsTaxInvoice: true,
		Items: []DraftOrderItemInput{
			{SKU: "NET-CAT6-10M", Quantity: 5, OriginalText: "สายแลน 5 เส้น", MatchConfidence: 0.97},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// 5 * 185 = 925.00, VAT 7% = 64.75, GrandTotal = 989.75
	if draft.SubTotal != 925.00 || draft.VatAmount != 64.75 || draft.GrandTotal != 989.75 {
		t.Fatalf("unexpected totals: sub=%.2f vat=%.2f grand=%.2f", draft.SubTotal, draft.VatAmount, draft.GrandTotal)
	}
	if draft.HasStockWarnings {
		t.Fatalf("expected no stock warnings")
	}
}

func TestOrderAgent_MultiTurnToolCallingLoop(t *testing.T) {
	db := setupTestDB(t)
	exec := NewToolExecutor(db)

	mock := &mockLLM{
		responses: []*GeminiResponse{
			// Turn 1: Agent calls search_products
			{
				Candidates: []struct {
					Content GeminiContent `json:"content"`
				}{{
					Content: GeminiContent{
						Role: "model",
						Parts: []GeminiPart{{
							FunctionCall: &GeminiFunctionCall{
								Name: "search_products",
								Args: map[string]any{"query": "สายแลน"},
							},
						}},
					},
				}},
			},
			// Turn 2: Agent calls check_inventory
			{
				Candidates: []struct {
					Content GeminiContent `json:"content"`
				}{{
					Content: GeminiContent{
						Role: "model",
						Parts: []GeminiPart{{
							FunctionCall: &GeminiFunctionCall{
								Name: "check_inventory",
								Args: map[string]any{"sku": "NET-CAT6-10M", "quantity": 5},
							},
						}},
					},
				}},
			},
			// Turn 3: Agent calls create_draft_order
			{
				Candidates: []struct {
					Content GeminiContent `json:"content"`
				}{{
					Content: GeminiContent{
						Role: "model",
						Parts: []GeminiPart{{
							FunctionCall: &GeminiFunctionCall{
								Name: "create_draft_order",
								Args: map[string]any{
									"customer_name": "คุณสมชาย",
									"items": []map[string]any{
										{"sku": "NET-CAT6-10M", "quantity": 5, "original_text": "สายแลน 5 เส้น", "match_confidence": 0.98},
									},
								},
							},
						}},
					},
				}},
			},
		},
	}

	ag := NewOrderAgent(mock, exec)
	res, err := ag.Run(context.Background(), "คุณสมชาย สั่งสายแลน 5 เส้นครับ")
	if err != nil {
		t.Fatalf("expected agent success, got err: %v", err)
	}
	if res.Turns != 3 {
		t.Fatalf("expected 3 turns, got %d", res.Turns)
	}
	if len(res.ToolCalls) != 3 {
		t.Fatalf("expected 3 tool calls, got %d", len(res.ToolCalls))
	}
	if res.Draft == nil || res.Draft.GrandTotal != 989.75 {
		t.Fatalf("unexpected draft: %+v", res.Draft)
	}
}

func TestOrderAgent_RetriesOnMalformedTextAndRecovers(t *testing.T) {
	db := setupTestDB(t)
	exec := NewToolExecutor(db)

	mock := &mockLLM{
		responses: []*GeminiResponse{
			// Turn 1: LLM returns plain text instead of tool call -> triggers retry
			{
				Candidates: []struct {
					Content GeminiContent `json:"content"`
				}{{
					Content: GeminiContent{
						Role:  "model",
						Parts: []GeminiPart{{Text: "โอเคครับ เดี๋ยวเช็กให้"}},
					},
				}},
			},
			// Turn 2: LLM recovers and calls create_draft_order
			{
				Candidates: []struct {
					Content GeminiContent `json:"content"`
				}{{
					Content: GeminiContent{
						Role: "model",
						Parts: []GeminiPart{{
							FunctionCall: &GeminiFunctionCall{
								Name: "create_draft_order",
								Args: map[string]any{
									"customer_name": "คุณนภา",
									"items": []map[string]any{
										{"sku": "OFC-A4-IDEA-BOX", "quantity": 2, "match_confidence": 0.95},
									},
								},
							},
						}},
					},
				}},
			},
		},
	}

	ag := NewOrderAgent(mock, exec)
	res, err := ag.Run(context.Background(), "คุณนภา เอา Idea Work A4 2 กล่อง")
	if err != nil {
		t.Fatalf("expected recovery after retry, got err: %v", err)
	}
	if res.Retries != 1 {
		t.Fatalf("expected 1 retry, got %d", res.Retries)
	}
	if res.Draft == nil || len(res.Draft.Items) != 1 || res.Draft.Items[0].SKU != "OFC-A4-IDEA-BOX" {
		t.Fatalf("unexpected draft: %+v", res.Draft)
	}
}

func TestOrderAgent_ReturnsErrorForFallbackOnLLMOutage(t *testing.T) {
	db := setupTestDB(t)
	exec := NewToolExecutor(db)

	mock := &mockLLM{
		errs: []error{errors.New("gemini api returned status 503")},
	}

	ag := NewOrderAgent(mock, exec)
	_, err := ag.Run(context.Background(), "สั่งสายแลน 5 เส้น")
	if err == nil {
		t.Fatalf("expected error on LLM outage so OrderService can fall back cleanly")
	}
}
