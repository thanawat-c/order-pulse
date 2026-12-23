package services

import (
	"context"
	"errors"
	"fmt"
	"github.com/google/uuid"
	"github.com/thanawat-c/order-pulse/backend/internal/agent"
	"github.com/thanawat-c/order-pulse/backend/internal/config"
	"github.com/thanawat-c/order-pulse/backend/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"sort"
	"strings"
	"sync"
	"time"
)

var (
	ErrEmptyOrderItems       = errors.New("order must contain at least one item")
	ErrInsufficientStock     = errors.New("insufficient stock for one or more items")
	ErrProductNotFound       = errors.New("product not found")
	ErrOrderNotFound         = errors.New("order not found")
	ErrOrderAlreadyCancelled = errors.New("order is already cancelled")
	ErrChatAlreadyBilled     = errors.New("แชทนี้ได้รับการยืนยันออกบิลไปแล้ว")
)

type ConfirmOrderItemInput struct {
	ProductID       uint    `json:"product_id" binding:"required"`
	Quantity        int     `json:"quantity" binding:"required,min=1"`
	OriginalRawText string  `json:"original_raw_text"`
	MatchConfidence float64 `json:"match_confidence"`
}

type ConfirmOrderRequest struct {
	IdempotencyKey    string                  `json:"idempotency_key"`
	InboxMessageID    uint                    `json:"inbox_message_id"`
	CustomerName      string                  `json:"customer_name" binding:"required"`
	CustomerCompany   string                  `json:"customer_company"`
	CustomerPhone     string                  `json:"customer_phone"`
	ShippingAddress   string                  `json:"shipping_address"`
	TaxID             string                  `json:"tax_id"`
	NeedsTaxInvoice   bool                    `json:"needs_tax_invoice"`
	SourceChannel     string                  `json:"source_channel"`
	LineUserID        string                  `json:"line_user_id"`
	RawChatText       string                  `json:"raw_chat_text"`
	ExtractionEngine  string                  `json:"extraction_engine"`
	ExtractionLatency int64                   `json:"extraction_latency_ms"`
	PaymentMethod     string                  `json:"payment_method"`
	Notes             string                  `json:"notes"`
	Items             []ConfirmOrderItemInput `json:"items" binding:"required,min=1"`
}

type DashboardStats struct {
	TotalOrders           int64                  `json:"total_orders"`
	TotalRevenue          float64                `json:"total_revenue"`
	TotalProducts         int64                  `json:"total_products"`
	LowStockCount         int64                  `json:"low_stock_count"`
	OutOfStockCount       int64                  `json:"out_of_stock_count"`
	AvgConfidence         float64                `json:"avg_confidence"`
	AvgLatencyMs          int64                  `json:"avg_latency_ms"`
	EstimatedMinutesSaved int64                  `json:"estimated_minutes_saved"`
	RecentMovements       []models.StockMovement `json:"recent_movements"`
}

type OrderService struct {
	db          *gorm.DB
	aiExtractor *AIExtractorService
	orderAgent  *agent.OrderAgent
	mu          sync.Mutex // Serializes write transactions cleanly across SQLite & Postgres
}

func NewOrderService(db *gorm.DB, aiExtractor *AIExtractorService) *OrderService {
	toolExec := agent.NewToolExecutor(db)
	return &OrderService{
		db:          db,
		aiExtractor: aiExtractor,
		orderAgent:  agent.NewOrderAgent(nil, toolExec),
	}
}

func (s *OrderService) DBHealth() (string, error) {
	sqlDB, err := s.db.DB()
	if err != nil {
		return s.db.Dialector.Name(), err
	}
	return s.db.Dialector.Name(), sqlDB.Ping()
}

func (s *OrderService) ParseChatOrder(rawText string) (*ParseOrderResult, error) {
	start := time.Now()

	// Phase 2: Input Guardrail (blocks prompt injection, price tampering, and off-topic queries BEFORE LLM)
	inputGuard := agent.CheckInput(rawText)
	if inputGuard.Blocked {
		latency := time.Since(start).Milliseconds()
		res := &ParseOrderResult{
			Items:             make([]ParsedOrderItem, 0),
			UnmatchedItems:    make([]string, 0),
			ExtractionEngine:  "OrderPulse Guardrail (Blocked)",
			ExtractionLatency: latency,
			Guardrail:         &inputGuard,
		}
		s.recordAgentTrace(rawText, res.ExtractionEngine, "BLOCKED", latency, 0, 0, 0, 0, nil, &inputGuard)
		return res, nil
	}

	var catalog []models.Product
	if err := s.db.Order("id ASC").Find(&catalog).Error; err != nil {
		return nil, err
	}

	// Phase 1: Attempt live Agentic Tool Calling first when GEMINI_API_KEY is configured.
	if s.orderAgent != nil && s.orderAgent.Enabled() {
		ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
		defer cancel()

		if agentRes, err := s.orderAgent.Run(ctx, rawText); err == nil && agentRes != nil && agentRes.Draft != nil {
			outGuard := agent.ValidateOutput(agentRes.Draft, s.db)
			parsed := mapAgentResultToParseResult(agentRes, catalog)
			parsed.Guardrail = &outGuard
			s.recordAgentTrace(rawText, parsed.ExtractionEngine, "SUCCESS", agentRes.LatencyMs, agentRes.Turns, agentRes.PromptTokens, agentRes.CandidateTokens, len(parsed.Items), agentRes.ToolCalls, &outGuard)
			return parsed, nil
		}
	}

	// Deterministic Hybrid Thai/English NLP fallback (zero downtime if LLM fails or key is unset)
	res, err := s.aiExtractor.ParseChatOrder(rawText, catalog)
	if err != nil {
		return nil, err
	}
	res.Guardrail = buildOutputGuardrailForParseResult(res, &inputGuard)
	traceStatus := "FALLBACK"
	if s.orderAgent == nil || !s.orderAgent.Enabled() {
		traceStatus = "SUCCESS"
	}
	s.recordAgentTrace(rawText, res.ExtractionEngine, traceStatus, res.ExtractionLatency, 0, 0, 0, len(res.Items), nil, res.Guardrail)
	return res, nil
}

func buildOutputGuardrailForParseResult(res *ParseOrderResult, base *agent.GuardrailReport) *agent.GuardrailReport {
	rep := agent.GuardrailReport{
		Status:       agent.GuardrailPass,
		Blocked:      false,
		Flags:        append([]string{}, base.Flags...),
		Warnings:     append([]string{}, base.Warnings...),
		RequiresHITL: true,
	}
	if len(res.Items) == 0 {
		rep.Status = agent.GuardrailWarn
		rep.Flags = append(rep.Flags, "AMBIGUOUS_ORDER")
		rep.Warnings = append(rep.Warnings, "ไม่พบรายการสินค้าที่ชัดเจนในข้อความ กรุณาตรวจสอบหรือเพิ่มสินค้าด้วยตนเอง")
		return &rep
	}
	for _, item := range res.Items {
		if item.RequestedQty > 500 {
			rep.Status = agent.GuardrailWarn
			rep.Flags = append(rep.Flags, "EXCESSIVE_QUANTITY")
			rep.Warnings = append(rep.Warnings, "พบสินค้าที่สั่งเกิน 500 หน่วยต่อรายการ กรุณาตรวจสอบจำนวนกับลูกค้าก่อนยืนยัน")
			break
		}
	}
	if res.OverallConfidence > 0 && res.OverallConfidence < 0.80 {
		rep.Status = agent.GuardrailWarn
		rep.Flags = append(rep.Flags, "LOW_CONFIDENCE")
		rep.Warnings = append(rep.Warnings, "ความมั่นใจโดยรวมต่ำกว่า 80% กรุณาตรวจสอบ SKU ก่อนตัดสต็อก")
	}
	if len(res.UnmatchedItems) > 0 {
		rep.Status = agent.GuardrailWarn
		rep.Flags = append(rep.Flags, "AMBIGUOUS_ORDER")
		rep.Warnings = append(rep.Warnings, fmt.Sprintf("มี %d รายการที่ไม่สามารถจับคู่ SKU ได้อัตโนมัติ กรุณาตรวจสอบเพิ่มเติม", len(res.UnmatchedItems)))
	}
	return &rep
}

func mapAgentResultToParseResult(agentRes *agent.AgentResult, catalog []models.Product) *ParseOrderResult {
	bySKU := make(map[string]models.Product, len(catalog))
	for _, p := range catalog {
		bySKU[strings.ToUpper(p.SKU)] = p
	}

	draft := agentRes.Draft
	out := &ParseOrderResult{
		CustomerName:      draft.CustomerName,
		CustomerCompany:   draft.CustomerCompany,
		CustomerPhone:     draft.CustomerPhone,
		ShippingAddress:   draft.ShippingAddress,
		TaxID:             draft.TaxID,
		NeedsTaxInvoice:   draft.NeedsTaxInvoice,
		Notes:             draft.Notes,
		Items:             make([]ParsedOrderItem, 0, len(draft.Items)),
		UnmatchedItems:    draft.UnmatchedItems,
		SubTotal:          draft.SubTotal,
		VatAmount:         draft.VatAmount,
		GrandTotal:        draft.GrandTotal,
		ExtractionEngine:  agentRes.Engine,
		ExtractionLatency: agentRes.LatencyMs,
		HasStockWarnings:  draft.HasStockWarnings,
		AgentTurns:        agentRes.Turns,
		ToolCalls:         agentRes.ToolCalls,
	}

	var confSum float64
	for _, item := range draft.Items {
		prod, ok := bySKU[strings.ToUpper(item.SKU)]
		if !ok {
			continue
		}
		pCopy := prod
		parsed := ParsedOrderItem{
			OriginalText:    item.OriginalText,
			RequestedQty:    item.RequestedQty,
			MatchedProduct:  &pCopy,
			MatchConfidence: item.MatchConfidence,
			MatchReason:     item.MatchReason,
			StockStatus:     item.StockStatus,
			AvailableStock:  item.AvailableStock,
			LineTotal:       item.LineTotal,
		}
		if item.StockStatus != "IN_STOCK" && prod.SubstituteSKU != "" {
			if sub, ok := bySKU[strings.ToUpper(prod.SubstituteSKU)]; ok {
				subCopy := sub
				parsed.SubstituteProduct = &subCopy
			}
		}
		confSum += item.MatchConfidence
		out.Items = append(out.Items, parsed)
	}
	if len(out.Items) > 0 {
		out.OverallConfidence = confSum / float64(len(out.Items))
	}
	return out
}

// ConfirmOrder atomically validates stock using row-level locking (SELECT ... FOR UPDATE)
// with deterministic lock ordering to prevent deadlocks, prevents duplicate billing via IdempotencyKey,
// deducts inventory, creates the confirmed Order, and logs StockMovements.
func (s *OrderService) ConfirmOrder(req ConfirmOrderRequest) (*models.Order, bool, error) {
	if len(req.Items) == 0 {
		return nil, false, ErrEmptyOrderItems
	}

	// Only use process-level mutex when running on embedded SQLite;
	// PostgreSQL uses native ACID row-level locking (SELECT ... FOR UPDATE) across instances.
	if s.db.Dialector.Name() != "postgres" {
		s.mu.Lock()
		defer s.mu.Unlock()
	}

	idemKey := strings.TrimSpace(req.IdempotencyKey)
	if idemKey == "" {
		idemKey = uuid.NewString()
	} else {
		var existing models.Order
		if err := s.db.Preload("Items").Where("idempotency_key = ?", idemKey).First(&existing).Error; err == nil {
			// Idempotent hit: return already confirmed order without double-deducting stock
			return &existing, true, nil
		}
	}

	// Coalesce duplicate ProductIDs and sort ascending by ProductID to guarantee
	// deterministic lock acquisition order and prevent deadlocks under concurrent multi-item transactions.
	mergedMap := make(map[uint]ConfirmOrderItemInput, len(req.Items))
	for _, it := range req.Items {
		if it.Quantity <= 0 {
			return nil, false, errors.New("จำนวนสินค้าต้องมากกว่า 0")
		}
		if prev, ok := mergedMap[it.ProductID]; ok {
			prev.Quantity += it.Quantity
			mergedMap[it.ProductID] = prev
		} else {
			mergedMap[it.ProductID] = it
		}
	}
	sortedItems := make([]ConfirmOrderItemInput, 0, len(mergedMap))
	for _, it := range mergedMap {
		sortedItems = append(sortedItems, it)
	}
	sort.SliceStable(sortedItems, func(i, j int) bool {
		return sortedItems[i].ProductID < sortedItems[j].ProductID
	})

	var confirmedOrder models.Order

	err := s.db.Transaction(func(tx *gorm.DB) error {
		// Re-check idempotency key inside transaction to guard against concurrent duplicate submissions
		var existingInTx models.Order
		if err := tx.Preload("Items").Where("idempotency_key = ?", idemKey).First(&existingInTx).Error; err == nil {
			confirmedOrder = existingInTx
			return nil
		}

		// Guard against double-billing an already PROCESSED chat message
		if req.InboxMessageID > 0 {
			var inboxMsg models.ChatMessage
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&inboxMsg, req.InboxMessageID).Error; err == nil {
				if inboxMsg.Status == "PROCESSED" && inboxMsg.OrderNumber != "" {
					return fmt.Errorf("%w (%s)", ErrChatAlreadyBilled, inboxMsg.OrderNumber)
				}
			}
		}

		var orderItems []models.OrderItem
		var movements []models.StockMovement
		var subTotal float64

		var seqCount int64
		tx.Model(&models.Order{}).Count(&seqCount)
		orderNumber := fmt.Sprintf("ORD-%s-%03d-%s",
			time.Now().Format("20060102"),
			seqCount+1,
			strings.ToUpper(uuid.NewString()[:4]),
		)

		for _, itemInput := range sortedItems {
			var prod models.Product
			// Acquire pessimistic row-level lock (SELECT ... FOR UPDATE) on the product row
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&prod, itemInput.ProductID).Error; err != nil {
				return fmt.Errorf("%w (ID: %d)", ErrProductNotFound, itemInput.ProductID)
			}

			if prod.Stock < itemInput.Quantity {
				return fmt.Errorf("%w: %s (คงเหลือ %d %s, ต้องการ %d %s)",
					ErrInsufficientStock, prod.Name, prod.Stock, prod.Unit, itemInput.Quantity, prod.Unit)
			}

			// Conditional atomic stock update
			res := tx.Model(&models.Product{}).
				Where("id = ? AND stock >= ?", prod.ID, itemInput.Quantity).
				Update("stock", gorm.Expr("stock - ?", itemInput.Quantity))
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected == 0 {
				return fmt.Errorf("%w: %s", ErrInsufficientStock, prod.Name)
			}

			newBalance := prod.Stock - itemInput.Quantity
			lineTotal := float64(itemInput.Quantity) * prod.UnitPrice
			subTotal += lineTotal

			conf := itemInput.MatchConfidence
			if conf <= 0 {
				conf = 0.98
			}

			orderItems = append(orderItems, models.OrderItem{
				ProductID:       prod.ID,
				SKU:             prod.SKU,
				ProductName:     prod.Name,
				Unit:            prod.Unit,
				Quantity:        itemInput.Quantity,
				UnitPrice:       prod.UnitPrice,
				LineTotal:       lineTotal,
				OriginalRawText: itemInput.OriginalRawText,
				MatchConfidence: conf,
			})

			movements = append(movements, models.StockMovement{
				ProductID:    prod.ID,
				SKU:          prod.SKU,
				ProductName:  prod.Name,
				ChangeQty:    -itemInput.Quantity,
				BalanceAfter: newBalance,
				DocType:      "ORDER_DEDUCTION",
				Reason:       "ตัดสต็อกจากการยืนยันคำสั่งซื้อ",
				ReferenceID:  orderNumber,
				CreatedAt:    time.Now(),
			})
		}

		vatAmount := float64(int(subTotal*7+0.5)) / 100.0
		grandTotal := subTotal + vatAmount

		channel := req.SourceChannel
		if channel == "" {
			channel = "LINE OA"
		}
		engine := req.ExtractionEngine
		if engine == "" {
			engine = "OrderPulse Hybrid Semantic NLP Engine"
		}

		payMethod := strings.ToUpper(strings.TrimSpace(req.PaymentMethod))
		if payMethod == "" {
			payMethod = "TRANSFER"
		}
		payStatus := "UNPAID"
		if payMethod == "CREDIT_30D" {
			payStatus = "CREDIT"
		}

		lineUserID := strings.TrimSpace(req.LineUserID)
		if lineUserID == "" && req.InboxMessageID > 0 {
			var chatMsg models.ChatMessage
			if err := tx.First(&chatMsg, req.InboxMessageID).Error; err == nil {
				lineUserID = chatMsg.LineUserID
			}
		}

		confirmedOrder = models.Order{
			OrderNumber:       orderNumber,
			IdempotencyKey:    idemKey,
			CustomerName:      req.CustomerName,
			CustomerCompany:   req.CustomerCompany,
			CustomerPhone:     req.CustomerPhone,
			ShippingAddress:   req.ShippingAddress,
			TaxID:             req.TaxID,
			NeedsTaxInvoice:   req.NeedsTaxInvoice,
			SourceChannel:     channel,
			LineUserID:        lineUserID,
			RawChatText:       req.RawChatText,
			ExtractionEngine:  engine,
			ExtractionLatency: req.ExtractionLatency,
			SubTotal:          subTotal,
			VatAmount:         vatAmount,
			GrandTotal:        grandTotal,
			Status:            "CONFIRMED",
			PaymentStatus:     payStatus,
			PaymentMethod:     payMethod,
			Notes:             req.Notes,
			Items:             orderItems,
			CreatedAt:         time.Now(),
		}

		if err := tx.Create(&confirmedOrder).Error; err != nil {
			return err
		}

		if len(movements) > 0 {
			if err := tx.Create(&movements).Error; err != nil {
				return err
			}
		}

		if req.InboxMessageID > 0 {
			tx.Model(&models.ChatMessage{}).
				Where("id = ?", req.InboxMessageID).
				Updates(map[string]interface{}{
					"status":       "PROCESSED",
					"order_number": orderNumber,
				})
		}

		return nil
	})

	if err != nil {
		return nil, false, err
	}

	// Proactively push confirmation receipt to customer's LINE if linked to a LINE userId
	// (Skip push if confirmed directly from LINE webhook reply to avoid duplicate message)
	if confirmedOrder.LineUserID != "" && !strings.Contains(req.Notes, "[LINE_SELF_CONFIRMED]") {
		go func(uid string, ord models.Order) {
			_ = SendLinePushMessage(uid, FormatLineConfirmedOrderPush(&ord), true)
		}(confirmedOrder.LineUserID, confirmedOrder)
	}

	return &confirmedOrder, false, nil
}

func (s *OrderService) GetOrders() ([]models.Order, error) {
	var orders []models.Order
	if err := s.db.Preload("Items").Order("created_at DESC, id DESC").Find(&orders).Error; err != nil {
		return nil, err
	}
	return orders, nil
}

func (s *OrderService) GetOrderByID(id uint) (*models.Order, error) {
	var order models.Order
	if err := s.db.Preload("Items").First(&order, id).Error; err != nil {
		return nil, err
	}
	return &order, nil
}

func (s *OrderService) UpdateOrderPayment(orderID uint, paymentStatus, paymentMethod, paymentRef string) (*models.Order, error) {
	var order models.Order
	if err := s.db.Preload("Items").First(&order, orderID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrOrderNotFound
		}
		return nil, err
	}
	if order.Status == "CANCELLED" {
		return nil, ErrOrderAlreadyCancelled
	}

	status := strings.ToUpper(strings.TrimSpace(paymentStatus))
	if status != "" {
		order.PaymentStatus = status
	}
	method := strings.ToUpper(strings.TrimSpace(paymentMethod))
	if method != "" {
		order.PaymentMethod = method
	}
	if ref := strings.TrimSpace(paymentRef); ref != "" {
		order.PaymentRef = ref
	}
	if order.PaymentStatus == "PAID" {
		now := time.Now()
		order.PaidAt = &now
	}

	if err := s.db.Save(&order).Error; err != nil {
		return nil, err
	}

	// Notify customer on LINE when payment is confirmed as PAID
	if order.PaymentStatus == "PAID" {
		lineUID := strings.TrimSpace(order.LineUserID)
		if lineUID == "" {
			var linkedMsg models.ChatMessage
			if err := s.db.Where("order_number = ? OR LOWER(sender_name) = LOWER(?)", order.OrderNumber, order.CustomerName).
				Order("id DESC").First(&linkedMsg).Error; err == nil {
				lineUID = linkedMsg.LineUserID
			}
		}
		if lineUID != "" {
			go func(uid string, ord models.Order) {
				_ = SendLinePushMessage(uid, FormatLinePaymentConfirmedPush(&ord), false)
			}(lineUID, order)
		}
	}

	return &order, nil
}

func (s *OrderService) CancelOrder(orderID uint, reason string) (*models.Order, error) {
	if s.db.Dialector.Name() != "postgres" {
		s.mu.Lock()
		defer s.mu.Unlock()
	}

	var cancelledOrder models.Order

	err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Preload("Items").First(&cancelledOrder, orderID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrOrderNotFound
			}
			return err
		}

		if cancelledOrder.Status == "CANCELLED" {
			return ErrOrderAlreadyCancelled
		}

		// Sort items by ProductID ascending to prevent deadlocks
		itemsCopy := make([]models.OrderItem, len(cancelledOrder.Items))
		copy(itemsCopy, cancelledOrder.Items)
		sort.SliceStable(itemsCopy, func(i, j int) bool {
			return itemsCopy[i].ProductID < itemsCopy[j].ProductID
		})

		if strings.TrimSpace(reason) == "" {
			reason = "Order Cancelled (Stock Reversed)"
		}

		var movements []models.StockMovement
		for _, item := range itemsCopy {
			var prod models.Product
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&prod, item.ProductID).Error; err != nil {
				return fmt.Errorf("%w (ID: %d)", ErrProductNotFound, item.ProductID)
			}

			newBalance := prod.Stock + item.Quantity
			if err := tx.Model(&prod).Update("stock", newBalance).Error; err != nil {
				return err
			}

			movements = append(movements, models.StockMovement{
				ProductID:    prod.ID,
				SKU:          prod.SKU,
				ProductName:  prod.Name,
				ChangeQty:    item.Quantity,
				BalanceAfter: newBalance,
				DocType:      "RESTOCK_REVERSAL",
				Reason:       fmt.Sprintf("คืนสต็อกจากการยกเลิกบิล: %s", reason),
				ReferenceID:  cancelledOrder.OrderNumber,
				CreatedAt:    time.Now(),
			})
		}

		cancelledOrder.Status = "CANCELLED"
		if err := tx.Model(&cancelledOrder).Update("status", "CANCELLED").Error; err != nil {
			return err
		}

		if len(movements) > 0 {
			if err := tx.Create(&movements).Error; err != nil {
				return err
			}
		}

		tx.Model(&models.ChatMessage{}).
			Where("order_number = ?", cancelledOrder.OrderNumber).
			Updates(map[string]interface{}{
				"status":       "PENDING",
				"order_number": "",
			})

		return nil
	})

	if err != nil {
		return nil, err
	}

	// Notify customer on LINE if the admin cancelled the order from the web UI
	if !strings.Contains(reason, "ผ่าน LINE OA") {
		lineUID := strings.TrimSpace(cancelledOrder.LineUserID)
		if lineUID == "" {
			var linkedMsg models.ChatMessage
			if err := s.db.Where("order_number = ?", cancelledOrder.OrderNumber).First(&linkedMsg).Error; err == nil {
				lineUID = linkedMsg.LineUserID
			} else if err := s.db.Where("LOWER(sender_name) = LOWER(?)", cancelledOrder.CustomerName).Order("id DESC").First(&linkedMsg).Error; err == nil {
				lineUID = linkedMsg.LineUserID
			}
		}
		if lineUID != "" {
			go func(uid string, ord models.Order, rsn string) {
				_ = SendLinePushCancelledOrder(uid, FormatLineCancelledOrderPush(&ord, rsn))
			}(lineUID, cancelledOrder, reason)
		}
	}

	return &cancelledOrder, nil
}

func (s *OrderService) ResetDemoData() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return config.SeedInitialData(s.db, true)
}
