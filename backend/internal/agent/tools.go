package agent

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"

	"github.com/thanawat-c/order-pulse/backend/internal/models"
	"gorm.io/gorm"
)

// ToolExecutor executes PostgreSQL/SQLite-backed tools requested by the AI Agent.
type ToolExecutor struct {
	db *gorm.DB
}

func NewToolExecutor(db *gorm.DB) *ToolExecutor {
	return &ToolExecutor{db: db}
}

// ToolDeclarations returns the Gemini functionDeclarations schema for all Agent tools.
func (t *ToolExecutor) ToolDeclarations() []map[string]any {
	return []map[string]any{
		{
			"name":        "search_products",
			"description": "Search the B2B inventory catalog by Thai/English product name, alias, category, or SKU. Returns matching products with exact SKU, unit, unit_price, and available stock.",
			"parameters": map[string]any{
				"type": "OBJECT",
				"properties": map[string]any{
					"query": map[string]any{
						"type":        "STRING",
						"description": "Search keyword in Thai or English (e.g., 'สายแลน', 'ปลั๊กพ่วง', 'กระดาษ A4', 'NET-CAT6-10M').",
					},
				},
				"required": []string{"query"},
			},
		},
		{
			"name":        "check_inventory",
			"description": "Verify real-time stock availability for a specific SKU and requested quantity. Also returns substitute SKU recommendation if stock is insufficient or out of stock.",
			"parameters": map[string]any{
				"type": "OBJECT",
				"properties": map[string]any{
					"sku": map[string]any{
						"type":        "STRING",
						"description": "Exact product SKU returned from search_products.",
					},
					"quantity": map[string]any{
						"type":        "INTEGER",
						"description": "Requested order quantity (must be >= 1).",
					},
				},
				"required": []string{"sku", "quantity"},
			},
		},
		{
			"name":        "create_draft_order",
			"description": "Create a validated structured draft order in JSON format using exact SKUs verified from search_products and check_inventory. Unit prices and VAT (7%) are calculated strictly from the database.",
			"parameters": map[string]any{
				"type": "OBJECT",
				"properties": map[string]any{
					"customer_id": map[string]any{
						"type":        "STRING",
						"description": "Optional customer identifier or LINE user ID if present.",
					},
					"customer_name": map[string]any{
						"type":        "STRING",
						"description": "Customer contact name extracted from the chat message.",
					},
					"customer_company": map[string]any{
						"type":        "STRING",
						"description": "Customer company or shop name.",
					},
					"customer_phone": map[string]any{
						"type":        "STRING",
						"description": "Customer phone number.",
					},
					"shipping_address": map[string]any{
						"type":        "STRING",
						"description": "Delivery address.",
					},
					"tax_id": map[string]any{
						"type":        "STRING",
						"description": "13-digit Thai Tax ID if provided.",
					},
					"needs_tax_invoice": map[string]any{
						"type":        "BOOLEAN",
						"description": "True if customer requested a tax invoice (ใบกำกับภาษี).",
					},
					"notes": map[string]any{
						"type":        "STRING",
						"description": "Additional delivery notes or remarks.",
					},
					"items": map[string]any{
						"type":        "ARRAY",
						"description": "List of verified order line items.",
						"items": map[string]any{
							"type": "OBJECT",
							"properties": map[string]any{
								"sku": map[string]any{
									"type":        "STRING",
									"description": "Exact SKU from catalog.",
								},
								"quantity": map[string]any{
									"type":        "INTEGER",
									"description": "Requested quantity (>= 1).",
								},
								"original_text": map[string]any{
									"type":        "STRING",
									"description": "Original phrase from customer chat.",
								},
								"match_confidence": map[string]any{
									"type":        "NUMBER",
									"description": "Confidence score between 0.0 and 1.0.",
								},
								"match_reason": map[string]any{
									"type":        "STRING",
									"description": "Short Thai explanation of why this SKU matched.",
								},
							},
							"required": []string{"sku", "quantity"},
						},
					},
				},
				"required": []string{"items"},
			},
		},
	}
}

// ProductSearchItem is the compact product record returned by search_products.
type ProductSearchItem struct {
	SKU           string  `json:"sku"`
	Name          string  `json:"name"`
	Category      string  `json:"category"`
	Unit          string  `json:"unit"`
	UnitPrice     float64 `json:"unit_price"`
	Stock         int     `json:"stock"`
	MinStock      int     `json:"min_stock"`
	SubstituteSKU string  `json:"substitute_sku,omitempty"`
}

// InventoryCheckResult is returned by check_inventory.
type InventoryCheckResult struct {
	Found             bool               `json:"found"`
	SKU               string             `json:"sku"`
	Name              string             `json:"name,omitempty"`
	Unit              string             `json:"unit,omitempty"`
	UnitPrice         float64            `json:"unit_price,omitempty"`
	AvailableStock    int                `json:"available_stock"`
	RequestedQty      int                `json:"requested_qty"`
	StockStatus       string             `json:"stock_status"` // IN_STOCK, INSUFFICIENT_STOCK, OUT_OF_STOCK, NOT_FOUND
	SubstituteProduct *ProductSearchItem `json:"substitute_product,omitempty"`
}

// SearchProducts implements tool #1: search_products(query).
func (t *ToolExecutor) SearchProducts(query string) ([]ProductSearchItem, error) {
	q := strings.ToLower(strings.TrimSpace(query))
	var products []models.Product
	if err := t.db.Order("id ASC").Find(&products).Error; err != nil {
		return nil, err
	}

	if q == "" {
		results := make([]ProductSearchItem, 0, len(products))
		for _, p := range products {
			results = append(results, toProductSearchItem(p))
		}
		return results, nil
	}

	tokens := strings.Fields(q)
	type scored struct {
		item  ProductSearchItem
		score int
	}
	var matches []scored

	for _, p := range products {
		searchable := strings.ToLower(strings.Join([]string{
			p.SKU, p.Name, p.Category, p.Aliases, p.Description,
		}, " "))

		score := 0
		if strings.EqualFold(p.SKU, q) {
			score += 100
		}
		if strings.Contains(searchable, q) {
			score += 30
		}
		for _, tok := range tokens {
			if len(tok) >= 2 && strings.Contains(searchable, tok) {
				score += 10
			}
		}
		if score > 0 {
			matches = append(matches, scored{item: toProductSearchItem(p), score: score})
		}
	}

	// Simple descending sort by score (small catalog)
	for i := 0; i < len(matches); i++ {
		for j := i + 1; j < len(matches); j++ {
			if matches[j].score > matches[i].score {
				matches[i], matches[j] = matches[j], matches[i]
			}
		}
	}

	limit := 8
	if len(matches) < limit {
		limit = len(matches)
	}
	results := make([]ProductSearchItem, 0, limit)
	for i := 0; i < limit; i++ {
		results = append(results, matches[i].item)
	}
	return results, nil
}

// CheckInventory implements tool #2: check_inventory(sku, quantity).
func (t *ToolExecutor) CheckInventory(sku string, quantity int) (*InventoryCheckResult, error) {
	cleanSKU := strings.TrimSpace(sku)
	if cleanSKU == "" {
		return nil, fmt.Errorf("sku is required")
	}
	if quantity <= 0 {
		return nil, fmt.Errorf("quantity must be >= 1")
	}

	var product models.Product
	if err := t.db.Where("UPPER(sku) = UPPER(?)", cleanSKU).First(&product).Error; err != nil {
		return &InventoryCheckResult{
			Found:        false,
			SKU:          cleanSKU,
			RequestedQty: quantity,
			StockStatus:  "NOT_FOUND",
		}, nil
	}

	status := "IN_STOCK"
	if product.Stock <= 0 {
		status = "OUT_OF_STOCK"
	} else if product.Stock < quantity {
		status = "INSUFFICIENT_STOCK"
	}

	res := &InventoryCheckResult{
		Found:          true,
		SKU:            product.SKU,
		Name:           product.Name,
		Unit:           product.Unit,
		UnitPrice:      product.UnitPrice,
		AvailableStock: product.Stock,
		RequestedQty:   quantity,
		StockStatus:    status,
	}

	if status != "IN_STOCK" && product.SubstituteSKU != "" {
		var sub models.Product
		if err := t.db.Where("UPPER(sku) = UPPER(?)", product.SubstituteSKU).First(&sub).Error; err == nil {
			subItem := toProductSearchItem(sub)
			res.SubstituteProduct = &subItem
		}
	}

	return res, nil
}

type createDraftOrderArgs struct {
	CustomerID      string                `json:"customer_id"`
	CustomerName    string                `json:"customer_name"`
	CustomerCompany string                `json:"customer_company"`
	CustomerPhone   string                `json:"customer_phone"`
	ShippingAddress string                `json:"shipping_address"`
	TaxID           string                `json:"tax_id"`
	NeedsTaxInvoice bool                  `json:"needs_tax_invoice"`
	Notes           string                `json:"notes"`
	Items           []DraftOrderItemInput `json:"items"`
}

// CreateDraftOrder implements tool #3: create_draft_order(customer_id, items[]).
// Unit prices, stock availability, and VAT (7%) are ALWAYS computed from the database.
func (t *ToolExecutor) CreateDraftOrder(args createDraftOrderArgs) (*DraftOrderOutput, error) {
	if len(args.Items) == 0 {
		return nil, fmt.Errorf("items cannot be empty")
	}

	out := &DraftOrderOutput{
		CustomerID:      strings.TrimSpace(args.CustomerID),
		CustomerName:    strings.TrimSpace(args.CustomerName),
		CustomerCompany: strings.TrimSpace(args.CustomerCompany),
		CustomerPhone:   strings.TrimSpace(args.CustomerPhone),
		ShippingAddress: strings.TrimSpace(args.ShippingAddress),
		TaxID:           strings.TrimSpace(args.TaxID),
		NeedsTaxInvoice: args.NeedsTaxInvoice,
		Notes:           strings.TrimSpace(args.Notes),
		Items:           make([]ValidatedDraftItem, 0, len(args.Items)),
		UnmatchedItems:  make([]string, 0),
	}

	var subTotal float64
	for _, reqItem := range args.Items {
		sku := strings.TrimSpace(reqItem.SKU)
		if sku == "" {
			continue
		}
		if reqItem.Quantity <= 0 {
			return nil, fmt.Errorf("invalid quantity %d for SKU %s", reqItem.Quantity, sku)
		}

		var product models.Product
		if err := t.db.Where("UPPER(sku) = UPPER(?)", sku).First(&product).Error; err != nil {
			label := reqItem.OriginalText
			if label == "" {
				label = sku
			}
			out.UnmatchedItems = append(out.UnmatchedItems, label)
			continue
		}

		status := "IN_STOCK"
		if product.Stock <= 0 {
			status = "OUT_OF_STOCK"
			out.HasStockWarnings = true
		} else if product.Stock < reqItem.Quantity {
			status = "INSUFFICIENT_STOCK"
			out.HasStockWarnings = true
		}

		conf := reqItem.MatchConfidence
		if conf <= 0 || conf > 1 {
			conf = 0.92
		}
		reason := strings.TrimSpace(reqItem.MatchReason)
		if reason == "" {
			reason = "จับคู่ผ่าน AI Agent Tool Calling"
		}
		orig := strings.TrimSpace(reqItem.OriginalText)
		if orig == "" {
			orig = fmt.Sprintf("%s x %d %s", product.Name, reqItem.Quantity, product.Unit)
		}

		lineTotal := round2(product.UnitPrice * float64(reqItem.Quantity))
		subTotal += lineTotal

		out.Items = append(out.Items, ValidatedDraftItem{
			ProductID:       product.ID,
			SKU:             product.SKU,
			ProductName:     product.Name,
			Unit:            product.Unit,
			UnitPrice:       product.UnitPrice,
			RequestedQty:    reqItem.Quantity,
			AvailableStock:  product.Stock,
			StockStatus:     status,
			LineTotal:       lineTotal,
			OriginalText:    orig,
			MatchConfidence: conf,
			MatchReason:     reason,
			SubstituteSKU:   product.SubstituteSKU,
		})
	}

	out.SubTotal = round2(subTotal)
	out.VatAmount = round2(out.SubTotal * 0.07)
	out.GrandTotal = round2(out.SubTotal + out.VatAmount)

	if err := out.Validate(); err != nil {
		return nil, err
	}
	return out, nil
}

// Execute dispatches a tool call by name and returns (resultPayload, summary, draftIfCreated, error).
func (t *ToolExecutor) Execute(name string, args map[string]any) (map[string]any, string, *DraftOrderOutput, error) {
	rawArgs, err := json.Marshal(args)
	if err != nil {
		return nil, "", nil, fmt.Errorf("failed to marshal args for %s: %w", name, err)
	}

	switch name {
	case "search_products":
		var params struct {
			Query string `json:"query"`
		}
		if err := json.Unmarshal(rawArgs, &params); err != nil {
			return nil, "", nil, fmt.Errorf("invalid search_products args: %w", err)
		}
		items, err := t.SearchProducts(params.Query)
		if err != nil {
			return nil, "", nil, err
		}
		return map[string]any{
			"query":   params.Query,
			"count":   len(items),
			"results": items,
		}, fmt.Sprintf("query=%q -> %d matches", params.Query, len(items)), nil, nil

	case "check_inventory":
		var params struct {
			SKU      string `json:"sku"`
			Quantity int    `json:"quantity"`
		}
		if err := json.Unmarshal(rawArgs, &params); err != nil {
			return nil, "", nil, fmt.Errorf("invalid check_inventory args: %w", err)
		}
		res, err := t.CheckInventory(params.SKU, params.Quantity)
		if err != nil {
			return nil, "", nil, err
		}
		return map[string]any{
			"inventory": res,
		}, fmt.Sprintf("sku=%s qty=%d -> %s (stock=%d)", res.SKU, res.RequestedQty, res.StockStatus, res.AvailableStock), nil, nil

	case "create_draft_order":
		var params createDraftOrderArgs
		if err := json.Unmarshal(rawArgs, &params); err != nil {
			return nil, "", nil, fmt.Errorf("invalid create_draft_order args: %w", err)
		}
		draft, err := t.CreateDraftOrder(params)
		if err != nil {
			return nil, "", nil, err
		}
		return map[string]any{
			"status":      "DRAFT_CREATED",
			"draft_order": draft,
		}, fmt.Sprintf("items=%d grand_total=%.2f warnings=%v", len(draft.Items), draft.GrandTotal, draft.HasStockWarnings), draft, nil

	default:
		return nil, "", nil, fmt.Errorf("unknown tool: %s", name)
	}
}

func toProductSearchItem(p models.Product) ProductSearchItem {
	return ProductSearchItem{
		SKU:           p.SKU,
		Name:          p.Name,
		Category:      p.Category,
		Unit:          p.Unit,
		UnitPrice:     p.UnitPrice,
		Stock:         p.Stock,
		MinStock:      p.MinStock,
		SubstituteSKU: p.SubstituteSKU,
	}
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}
