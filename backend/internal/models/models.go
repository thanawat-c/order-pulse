package models

import "time"

// Product represents an item in the B2B wholesale inventory catalog.
type Product struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	SKU           string    `gorm:"uniqueIndex;size:32;not null" json:"sku"`
	Name          string    `gorm:"size:255;not null" json:"name"`
	Category      string    `gorm:"size:100;index;not null" json:"category"`
	Unit          string    `gorm:"size:50;not null" json:"unit"`
	UnitPrice     float64   `gorm:"not null" json:"unit_price"`
	CostPrice     float64   `gorm:"default:0" json:"cost_price"`
	Barcode       string    `gorm:"size:64" json:"barcode"`
	Supplier      string    `gorm:"size:150" json:"supplier"`
	SubstituteSKU string    `gorm:"size:32" json:"substitute_sku"`
	Stock         int       `gorm:"not null;default:0;check:stock >= 0" json:"stock"`
	MinStock      int       `gorm:"not null;default:5" json:"min_stock"`
	Aliases       string    `gorm:"type:text" json:"aliases"` // Comma-separated common chat nicknames/typos
	Description   string    `gorm:"type:text" json:"description"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// Order represents a confirmed B2B customer order generated from chat/PO extraction.
type Order struct {
	ID                uint        `gorm:"primaryKey" json:"id"`
	OrderNumber       string      `gorm:"uniqueIndex;size:40;not null" json:"order_number"`
	IdempotencyKey    string      `gorm:"uniqueIndex;size:100;not null" json:"idempotency_key"`
	CustomerName      string      `gorm:"size:200;not null" json:"customer_name"`
	CustomerCompany   string      `gorm:"size:200" json:"customer_company"`
	CustomerPhone     string      `gorm:"size:50" json:"customer_phone"`
	ShippingAddress   string      `gorm:"type:text" json:"shipping_address"`
	TaxID             string      `gorm:"size:30" json:"tax_id"`
	NeedsTaxInvoice   bool        `gorm:"default:false" json:"needs_tax_invoice"`
	SourceChannel     string      `gorm:"size:50;default:'LINE OA'" json:"source_channel"`
	LineUserID        string      `gorm:"size:80;index" json:"line_user_id"`
	RawChatText       string      `gorm:"type:text" json:"raw_chat_text"`
	ExtractionEngine  string      `gorm:"size:80" json:"extraction_engine"`
	ExtractionLatency int64       `json:"extraction_latency_ms"`
	SubTotal          float64     `gorm:"not null" json:"sub_total"`
	VatAmount         float64     `gorm:"not null" json:"vat_amount"`
	GrandTotal        float64     `gorm:"not null" json:"grand_total"`
	Status            string      `gorm:"size:30;default:'CONFIRMED'" json:"status"`
	PaymentStatus     string      `gorm:"size:30;default:'UNPAID'" json:"payment_status"`   // UNPAID, SLIP_UPLOADED, PAID, CREDIT
	PaymentMethod     string      `gorm:"size:40;default:'TRANSFER'" json:"payment_method"` // TRANSFER, CREDIT_30D, COD
	PaymentRef        string      `gorm:"size:120" json:"payment_ref"`
	PaidAt            *time.Time  `json:"paid_at"`
	Notes             string      `gorm:"type:text" json:"notes"`
	Items             []OrderItem `gorm:"foreignKey:OrderID;constraint:OnDelete:CASCADE" json:"items"`
	CreatedAt         time.Time   `json:"created_at"`
}

// OrderItem represents a line item inside a confirmed Order.
type OrderItem struct {
	ID              uint    `gorm:"primaryKey" json:"id"`
	OrderID         uint    `gorm:"index;not null" json:"order_id"`
	ProductID       uint    `gorm:"index;not null" json:"product_id"`
	SKU             string  `gorm:"size:32;not null" json:"sku"`
	ProductName     string  `gorm:"size:255;not null" json:"product_name"`
	Unit            string  `gorm:"size:50;not null" json:"unit"`
	Quantity        int     `gorm:"not null" json:"quantity"`
	UnitPrice       float64 `gorm:"not null" json:"unit_price"`
	LineTotal       float64 `gorm:"not null" json:"line_total"`
	OriginalRawText string  `gorm:"size:255" json:"original_raw_text"`
	MatchConfidence float64 `json:"match_confidence"`
}

// StockMovement records an immutable audit log for every inventory deduction or restock.
type StockMovement struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	ProductID    uint      `gorm:"index;not null" json:"product_id"`
	SKU          string    `gorm:"size:32;not null" json:"sku"`
	ProductName  string    `gorm:"size:255;not null" json:"product_name"`
	ChangeQty    int       `gorm:"not null" json:"change_qty"` // negative for order deduction, positive for restock
	BalanceAfter int       `gorm:"not null" json:"balance_after"`
	CostPrice    float64   `gorm:"default:0" json:"cost_price"`
	Supplier     string    `gorm:"size:150" json:"supplier"`
	BatchNo      string    `gorm:"size:60" json:"batch_no"`
	Inspector    string    `gorm:"size:100" json:"inspector"`
	DocType      string    `gorm:"size:40" json:"doc_type"` // GOODS_RECEIPT, ORDER_DEDUCTION, RESTOCK_REVERSAL, MANUAL_ADJUSTMENT
	Reason       string    `gorm:"size:120;not null" json:"reason"`
	ReferenceID  string    `gorm:"size:60" json:"reference_id"`
	CreatedAt    time.Time `json:"created_at"`
}

// AuditLog records immutable forensic activity trails of all back-office operations performed by staff.
type AuditLog struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	UserID     uint      `gorm:"index;not null" json:"user_id"`
	UserName   string    `gorm:"size:150;not null" json:"user_name"`
	UserEmail  string    `gorm:"size:120;not null" json:"user_email"`
	UserRole   string    `gorm:"size:30;not null" json:"user_role"`
	Action     string    `gorm:"size:60;index;not null" json:"action"`
	ActionName string    `gorm:"size:100;not null" json:"action_name"`
	EntityType string    `gorm:"size:40;index;not null" json:"entity_type"` // ORDER, INVENTORY, PRODUCT, USER, PERMISSION, AUTH, CHAT
	EntityID   string    `gorm:"size:80;index" json:"entity_id"`
	Details    string    `gorm:"type:text" json:"details"`
	IPAddress  string    `gorm:"size:50" json:"ip_address"`
	CreatedAt  time.Time `gorm:"index" json:"created_at"`
}

// RolePermission defines granular access control for each system role, configurable by SUPERADMIN.
type RolePermission struct {
	Role               string    `gorm:"primaryKey;size:30" json:"role"`
	RoleName           string    `gorm:"size:100;not null" json:"role_name"`
	Description        string    `gorm:"size:255" json:"description"`
	CanCancelOrders    bool      `gorm:"default:false" json:"can_cancel_orders"`
	CanManageInventory bool      `gorm:"default:false" json:"can_manage_inventory"`
	CanConfirmPayment  bool      `gorm:"default:false" json:"can_confirm_payment"`
	CanExportData      bool      `gorm:"default:true" json:"can_export_data"`
	UpdatedAt          time.Time `json:"updated_at"`
}

// ChatMessage represents an incoming customer message received via LINE OA / Facebook webhook
// waiting in the admin inbox queue for verification before stock deduction.
type ChatMessage struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	SenderName  string    `gorm:"size:150;not null" json:"sender_name"`
	LineUserID  string    `gorm:"size:80;index" json:"line_user_id"`
	Channel     string    `gorm:"size:50;default:'LINE OA'" json:"channel"`
	RawText     string    `gorm:"type:text;not null" json:"raw_text"`
	Status      string    `gorm:"size:30;index;default:'PENDING'" json:"status"` // PENDING, PROCESSED, or CANCELLED
	OrderNumber string    `gorm:"size:40" json:"order_number"`
	CreatedAt   time.Time `json:"created_at"`
}

// User represents an authenticated back-office staff/admin account.
type User struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Email        string    `gorm:"uniqueIndex;size:120;not null" json:"email"`
	PasswordHash string    `gorm:"size:255;not null" json:"-"`
	FullName     string    `gorm:"size:150;not null" json:"full_name"`
	Role         string    `gorm:"size:30;default:'ADMIN'" json:"role"`
	CreatedAt    time.Time `json:"created_at"`
}

// AgentTrace records observability telemetry for every AI Agent / Guardrail execution.
type AgentTrace struct {
	ID               uint      `gorm:"primaryKey" json:"id"`
	UserPrompt       string    `gorm:"type:text;not null" json:"user_prompt"`
	Engine           string    `gorm:"size:100;not null" json:"engine"`
	ToolCallsJSON    string    `gorm:"type:text" json:"tool_calls_json"`
	ToolCallCount    int       `gorm:"default:0" json:"tool_call_count"`
	AgentTurns       int       `gorm:"default:0" json:"agent_turns"`
	LatencyMs        int64     `gorm:"default:0" json:"latency_ms"`
	PromptTokens     int       `gorm:"default:0" json:"prompt_tokens"`
	CandidateTokens  int       `gorm:"default:0" json:"candidate_tokens"`
	EstimatedCostUSD float64   `gorm:"default:0" json:"estimated_cost_usd"`
	GuardrailStatus  string    `gorm:"size:20;index;default:'PASS'" json:"guardrail_status"`
	GuardrailFlags   string    `gorm:"size:255" json:"guardrail_flags"`
	Status           string    `gorm:"size:30;index;not null" json:"status"` // SUCCESS, BLOCKED, FALLBACK, ERROR
	ExtractedItems   int       `gorm:"default:0" json:"extracted_items"`
	CreatedAt        time.Time `gorm:"index" json:"created_at"`
}
