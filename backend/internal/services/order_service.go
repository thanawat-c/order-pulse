package services

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/thanawat-c/order-pulse/backend/internal/config"
	"github.com/thanawat-c/order-pulse/backend/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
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
	mu          sync.Mutex // Serializes write transactions cleanly across SQLite & Postgres
}

func NewOrderService(db *gorm.DB, aiExtractor *AIExtractorService) *OrderService {
	return &OrderService{
		db:          db,
		aiExtractor: aiExtractor,
	}
}

func (s *OrderService) DBHealth() (string, error) {
	sqlDB, err := s.db.DB()
	if err != nil {
		return s.db.Dialector.Name(), err
	}
	return s.db.Dialector.Name(), sqlDB.Ping()
}

func (s *OrderService) GetProducts(search, category string) ([]models.Product, error) {
	var products []models.Product
	q := s.db.Model(&models.Product{}).Order("category ASC, sku ASC")

	if category != "" && category != "ALL" {
		q = q.Where("category = ?", category)
	}
	if search != "" {
		like := "%" + strings.TrimSpace(search) + "%"
		q = q.Where("sku LIKE ? OR name LIKE ? OR aliases LIKE ?", like, like, like)
	}

	if err := q.Find(&products).Error; err != nil {
		return nil, err
	}
	return products, nil
}

type CreateProductInput struct {
	SKU           string  `json:"sku"`
	Name          string  `json:"name" binding:"required"`
	Category      string  `json:"category"`
	Unit          string  `json:"unit"`
	UnitPrice     float64 `json:"unit_price" binding:"required,min=1"`
	CostPrice     float64 `json:"cost_price"`
	Barcode       string  `json:"barcode"`
	Supplier      string  `json:"supplier"`
	SubstituteSKU string  `json:"substitute_sku"`
	Stock         int     `json:"stock"`
	MinStock      int     `json:"min_stock"`
	Aliases       string  `json:"aliases"`
	Description   string  `json:"description"`
}

func (s *OrderService) CreateProduct(in CreateProductInput) (*models.Product, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, errors.New("กรุณาระบุชื่อสินค้า")
	}
	sku := strings.ToUpper(strings.TrimSpace(in.SKU))
	if sku == "" {
		sku = fmt.Sprintf("SKU-%s", strings.ToUpper(uuid.NewString()[:6]))
	}
	var existingSKU models.Product
	if err := s.db.Where("UPPER(sku) = ?", sku).First(&existingSKU).Error; err == nil {
		return nil, fmt.Errorf("รหัสสินค้า %s มีอยู่ในคลังแล้ว", sku)
	}
	cat := strings.TrimSpace(in.Category)
	if cat == "" {
		cat = "General Supplies"
	}
	unit := strings.TrimSpace(in.Unit)
	if unit == "" {
		unit = "ชิ้น"
	}
	minStock := in.MinStock
	if minStock <= 0 {
		minStock = 5
	}
	initialStock := in.Stock
	if initialStock < 0 {
		initialStock = 0
	}
	aliases := strings.TrimSpace(in.Aliases)
	if aliases == "" {
		aliases = strings.ToLower(name)
	} else if !strings.Contains(strings.ToLower(aliases), strings.ToLower(name)) {
		aliases = strings.ToLower(name) + ", " + aliases
	}

	prod := models.Product{
		SKU:           sku,
		Name:          name,
		Category:      cat,
		Unit:          unit,
		UnitPrice:     in.UnitPrice,
		CostPrice:     in.CostPrice,
		Barcode:       strings.TrimSpace(in.Barcode),
		Supplier:      strings.TrimSpace(in.Supplier),
		SubstituteSKU: strings.ToUpper(strings.TrimSpace(in.SubstituteSKU)),
		Stock:         initialStock,
		MinStock:      minStock,
		Aliases:       aliases,
		Description:   strings.TrimSpace(in.Description),
		UpdatedAt:     time.Now(),
	}
	err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&prod).Error; err != nil {
			return err
		}
		if initialStock > 0 {
			mv := models.StockMovement{
				ProductID:    prod.ID,
				SKU:          prod.SKU,
				ProductName:  prod.Name,
				ChangeQty:    initialStock,
				BalanceAfter: initialStock,
				CostPrice:    in.CostPrice,
				Supplier:     strings.TrimSpace(in.Supplier),
				DocType:      "INITIAL_INVENTORY",
				Reason:       "รับสต็อกตั้งต้น (เพิ่มสินค้าใหม่)",
				ReferenceID:  fmt.Sprintf("INIT-%s-%s", time.Now().Format("150405"), strings.ToUpper(uuid.NewString()[:4])),
				CreatedAt:    time.Now(),
			}
			if err := tx.Create(&mv).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &prod, nil
}

func (s *OrderService) UpdateProduct(id uint, in CreateProductInput) (*models.Product, error) {
	var prod models.Product
	if err := s.db.First(&prod, id).Error; err != nil {
		return nil, ErrProductNotFound
	}
	if name := strings.TrimSpace(in.Name); name != "" {
		prod.Name = name
	}
	if sku := strings.ToUpper(strings.TrimSpace(in.SKU)); sku != "" {
		prod.SKU = sku
	}
	if cat := strings.TrimSpace(in.Category); cat != "" {
		prod.Category = cat
	}
	if unit := strings.TrimSpace(in.Unit); unit != "" {
		prod.Unit = unit
	}
	if in.UnitPrice > 0 {
		prod.UnitPrice = in.UnitPrice
	}
	if in.CostPrice > 0 {
		prod.CostPrice = in.CostPrice
	}
	if barcode := strings.TrimSpace(in.Barcode); barcode != "" {
		prod.Barcode = barcode
	}
	if supplier := strings.TrimSpace(in.Supplier); supplier != "" {
		prod.Supplier = supplier
	}
	prod.SubstituteSKU = strings.ToUpper(strings.TrimSpace(in.SubstituteSKU))
	if desc := strings.TrimSpace(in.Description); desc != "" {
		prod.Description = desc
	}
	if in.MinStock >= 0 {
		prod.MinStock = in.MinStock
	}
	aliases := strings.TrimSpace(in.Aliases)
	if aliases == "" {
		aliases = strings.ToLower(prod.Name)
	}
	prod.Aliases = aliases
	prod.UpdatedAt = time.Now()

	if err := s.db.Save(&prod).Error; err != nil {
		return nil, err
	}
	return &prod, nil
}

func (s *OrderService) ParseChatOrder(rawText string) (*ParseOrderResult, error) {
	var catalog []models.Product
	if err := s.db.Order("id ASC").Find(&catalog).Error; err != nil {
		return nil, err
	}
	return s.aiExtractor.ParseChatOrder(rawText, catalog)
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

type RestockInput struct {
	Quantity  int     `json:"quantity" binding:"required"`
	CostPrice float64 `json:"cost_price"`
	Supplier  string  `json:"supplier"`
	PONumber  string  `json:"po_number"`
	BatchNo   string  `json:"batch_no"`
	Inspector string  `json:"inspector"`
	Reason    string  `json:"reason"`
}

func (s *OrderService) AdjustProductStock(productID uint, in RestockInput) (*models.Product, error) {
	if s.db.Dialector.Name() != "postgres" {
		s.mu.Lock()
		defer s.mu.Unlock()
	}

	var updated models.Product
	err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&updated, productID).Error; err != nil {
			return ErrProductNotFound
		}
		newStock := updated.Stock + in.Quantity
		if newStock < 0 {
			newStock = 0
		}
		updates := map[string]interface{}{
			"stock": newStock,
		}
		if in.CostPrice > 0 {
			updates["cost_price"] = in.CostPrice
			updated.CostPrice = in.CostPrice
		}
		if err := tx.Model(&updated).Updates(updates).Error; err != nil {
			return err
		}
		updated.Stock = newStock

		reason := strings.TrimSpace(in.Reason)
		if reason == "" {
			if in.Quantity > 0 {
				reason = "รับสินค้าเข้าคลัง (Goods Receipt)"
			} else {
				reason = "ปรับสต็อกสินค้า (Stock Adjustment)"
			}
		}

		refID := strings.TrimSpace(in.PONumber)
		if refID == "" {
			refID = fmt.Sprintf("GR-%s-%s", time.Now().Format("150405"), strings.ToUpper(uuid.NewString()[:4]))
		}

		docType := "GOODS_RECEIPT"
		if in.Quantity < 0 {
			docType = "STOCK_ADJUSTMENT"
		}

		supplier := strings.TrimSpace(in.Supplier)
		if supplier == "" {
			supplier = updated.Supplier
		}

		mv := models.StockMovement{
			ProductID:    updated.ID,
			SKU:          updated.SKU,
			ProductName:  updated.Name,
			ChangeQty:    in.Quantity,
			BalanceAfter: newStock,
			CostPrice:    in.CostPrice,
			Supplier:     supplier,
			BatchNo:      strings.TrimSpace(in.BatchNo),
			Inspector:    strings.TrimSpace(in.Inspector),
			DocType:      docType,
			Reason:       reason,
			ReferenceID:  refID,
			CreatedAt:    time.Now(),
		}
		return tx.Create(&mv).Error
	})
	if err != nil {
		return nil, err
	}
	return &updated, nil
}

func (s *OrderService) AdjustProductStockSimple(productID uint, addQty int, reason string) (*models.Product, error) {
	return s.AdjustProductStock(productID, RestockInput{
		Quantity: addQty,
		Reason:   reason,
	})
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

func (s *OrderService) MarkCustomerOrderSlipUploaded(senderName, lineUserID, slipRef string) (string, error) {
	senderName = strings.TrimSpace(senderName)
	lineUserID = strings.TrimSpace(lineUserID)

	// 1. Find the customer's latest PROCESSED chat with a confirmed order
	var processedMsg models.ChatMessage
	qProc := s.db.Where("status = ? AND order_number <> ''", "PROCESSED")
	if lineUserID != "" {
		qProc = qProc.Where("line_user_id = ? OR LOWER(sender_name) = LOWER(?)", lineUserID, senderName)
	} else {
		qProc = qProc.Where("LOWER(sender_name) = LOWER(?)", senderName)
	}
	if err := qProc.Order("created_at DESC, id DESC").First(&processedMsg).Error; err == nil {
		var ord models.Order
		if err := s.db.Where("order_number = ? AND status = ?", processedMsg.OrderNumber, "CONFIRMED").First(&ord).Error; err == nil {
			ord.PaymentStatus = "SLIP_UPLOADED"
			if slipRef != "" {
				ord.PaymentRef = slipRef
			} else {
				ord.PaymentRef = fmt.Sprintf("แจ้งโอนผ่าน LINE (%s)", time.Now().Format("15:04"))
			}
			_ = s.db.Save(&ord).Error
			return fmt.Sprintf("💸 ได้รับหลักฐานการแจ้งชำระเงินสำหรับใบสั่งซื้อ %s (ยอด ฿%s) เรียบร้อยแล้วครับ\n⏳ เจ้าหน้าที่กำลังตรวจสอบยอดเงินและออกใบเสร็จให้สักครู่ครับ 🙏", ord.OrderNumber, formatMoney(ord.GrandTotal)), nil
		}
	}

	// 2. Or if their chat is still PENDING, append a note that customer notified payment/slip
	var pendingMsg models.ChatMessage
	qPend := s.db.Where("status = ?", "PENDING")
	if lineUserID != "" {
		qPend = qPend.Where("line_user_id = ? OR LOWER(sender_name) = LOWER(?)", lineUserID, senderName)
	} else {
		qPend = qPend.Where("LOWER(sender_name) = LOWER(?)", senderName)
	}
	if err := qPend.Order("created_at DESC, id DESC").First(&pendingMsg).Error; err == nil {
		return "ได้รับแจ้งการชำระเงิน/สลิปแล้วครับ เจ้าหน้าที่กำลังยืนยันใบสั่งซื้อและตรวจสอบยอดเงินให้สักครู่ครับ ขอบคุณครับ", nil
	}

	return "ได้รับข้อมูลการแจ้งชำระเงินเรียบร้อยแล้วครับ เจ้าหน้าที่กำลังตรวจสอบให้สักครู่ครับ", nil
}

// CancelOrder atomically transitions a CONFIRMED order to CANCELLED, restores stock for all line items
// using deterministic row-level locking, and records reversal StockMovements.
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

func (s *OrderService) GetInboxMessages() ([]models.ChatMessage, error) {
	var messages []models.ChatMessage
	if err := s.db.Order("created_at DESC, id DESC").Find(&messages).Error; err != nil {
		return nil, err
	}
	return messages, nil
}

func (s *OrderService) ReceiveWebhookMessage(senderName, channel, rawText string) (*models.ChatMessage, error) {
	return s.ReceiveWebhookMessageWithUser(senderName, "", channel, rawText)
}

func (s *OrderService) ReceiveWebhookMessageWithUser(senderName, lineUserID, channel, rawText string) (*models.ChatMessage, error) {
	rawText = strings.TrimSpace(rawText)
	if rawText == "" {
		return nil, errors.New("ข้อความแชทว่างเปล่า")
	}
	lineUserID = strings.TrimSpace(lineUserID)
	senderName = strings.TrimSpace(senderName)
	if senderName == "" {
		// Try extracting customer name from the raw text automatically if not provided by webhook profile
		var meta ParseOrderResult
		extractMetadataFromText(rawText, &meta)
		if meta.CustomerName != "" && meta.CustomerName != "ลูกค้าทั่วไป (ยังไม่ระบุชื่อ)" {
			if meta.CustomerCompany != "" {
				senderName = fmt.Sprintf("%s (%s)", meta.CustomerName, meta.CustomerCompany)
			} else {
				senderName = meta.CustomerName
			}
		} else {
			senderName = "ลูกค้า LINE OA"
		}
	}
	if strings.TrimSpace(channel) == "" {
		channel = "LINE OA"
	}

	// If the same customer already has an open PENDING chat (not yet billed into an order),
	// append the follow-up message to the existing chat thread so it stays in the SAME order.
	var existingPending models.ChatMessage
	if err := s.db.Where("LOWER(sender_name) = LOWER(?) AND status = ?", senderName, "PENDING").
		Order("created_at DESC, id DESC").
		First(&existingPending).Error; err == nil {
		existingPending.RawText = strings.TrimSpace(existingPending.RawText) + "\n" + rawText
		if lineUserID != "" {
			existingPending.LineUserID = lineUserID
		}
		if err := s.db.Save(&existingPending).Error; err != nil {
			return nil, err
		}
		return &existingPending, nil
	}

	msg := models.ChatMessage{
		SenderName: senderName,
		LineUserID: lineUserID,
		Channel:    channel,
		RawText:    rawText,
		Status:     "PENDING",
		CreatedAt:  time.Now(),
	}
	if err := s.db.Create(&msg).Error; err != nil {
		return nil, err
	}
	return &msg, nil
}

func (s *OrderService) UpdateInboxMessage(id uint, rawText string) (*models.ChatMessage, error) {
	rawText = strings.TrimSpace(rawText)
	if rawText == "" {
		return nil, errors.New("ข้อความแชทว่างเปล่า")
	}
	var msg models.ChatMessage
	if err := s.db.First(&msg, id).Error; err != nil {
		return nil, errors.New("ไม่พบข้อความแชท")
	}
	msg.RawText = rawText
	if err := s.db.Save(&msg).Error; err != nil {
		return nil, err
	}
	return &msg, nil
}

func (s *OrderService) CancelInboxMessage(id uint) (*models.ChatMessage, error) {
	var msg models.ChatMessage
	if err := s.db.First(&msg, id).Error; err != nil {
		return nil, errors.New("ไม่พบข้อความแชท")
	}
	if msg.Status == "PROCESSED" {
		return nil, errors.New("แชทนี้ยืนยันออกบิลไปแล้ว กรุณายกเลิกที่ใบสั่งซื้อแทน")
	}
	msg.Status = "CANCELLED"
	if err := s.db.Save(&msg).Error; err != nil {
		return nil, err
	}
	if msg.LineUserID != "" {
		go func(uid string) {
			_ = SendLinePushCancelledOrder(uid, "[แจ้งเตือน] ยกเลิกรายการสั่งซื้อร่าง\n━━━━━━━━━━━━━━\nเจ้าหน้าที่ได้ทำการยกเลิกรายการสั่งซื้อร่างนี้เรียบร้อยแล้วครับ\nหากคุณลูกค้าต้องการเปลี่ยนรายการ หรือสั่งซื้อสินค้าใหม่ สามารถพิมพ์แจ้งในแชทนี้ได้ตลอดเวลาครับ ขอบคุณครับ")
		}(msg.LineUserID)
	}
	return &msg, nil
}

func (s *OrderService) ReopenInboxMessage(id uint) (*models.ChatMessage, error) {
	var msg models.ChatMessage
	if err := s.db.First(&msg, id).Error; err != nil {
		return nil, errors.New("ไม่พบข้อความแชท")
	}
	if msg.Status == "PROCESSED" {
		return nil, errors.New("แชทนี้ยืนยันออกบิลไปแล้ว")
	}
	msg.Status = "PENDING"
	if err := s.db.Save(&msg).Error; err != nil {
		return nil, err
	}
	return &msg, nil
}

// CancelCustomerLatestOrderOrChat handles a customer tapping "❌ ขอยกเลิกคำสั่งซื้อ" or typing "ขอยกเลิก" on LINE.
// 1. If they have an open PENDING chat, it marks it CANCELLED.
// 2. If their latest chat was already PROCESSED into a CONFIRMED order, it cancels the order and restores stock.
func (s *OrderService) CancelCustomerLatestOrderOrChat(senderName, lineUserID string) (string, error) {
	senderName = strings.TrimSpace(senderName)
	lineUserID = strings.TrimSpace(lineUserID)

	// 1. Check for an active PENDING chat from this customer first
	var pendingMsg models.ChatMessage
	qPending := s.db.Where("status = ?", "PENDING")
	if lineUserID != "" {
		qPending = qPending.Where("line_user_id = ? OR LOWER(sender_name) = LOWER(?)", lineUserID, senderName)
	} else {
		qPending = qPending.Where("LOWER(sender_name) = LOWER(?)", senderName)
	}
	if err := qPending.Order("created_at DESC, id DESC").First(&pendingMsg).Error; err == nil {
		pendingMsg.Status = "CANCELLED"
		_ = s.db.Save(&pendingMsg).Error
		return "ยกเลิกรายการคำสั่งซื้อที่รอดำเนินการให้เรียบร้อยแล้วครับ\nหากต้องการสั่งสินค้าใหม่ สามารถพิมพ์แจ้งในแชทนี้ได้ตลอดเวลาครับ ขอบคุณครับ", nil
	}

	// 2. Otherwise check if their latest PROCESSED chat has a CONFIRMED order and cancel + restore stock
	var processedMsg models.ChatMessage
	qProc := s.db.Where("status = ? AND order_number <> ''", "PROCESSED")
	if lineUserID != "" {
		qProc = qProc.Where("line_user_id = ? OR LOWER(sender_name) = LOWER(?)", lineUserID, senderName)
	} else {
		qProc = qProc.Where("LOWER(sender_name) = LOWER(?)", senderName)
	}
	if err := qProc.Order("created_at DESC, id DESC").First(&processedMsg).Error; err == nil {
		var ord models.Order
		if err := s.db.Where("order_number = ? AND status = ?", processedMsg.OrderNumber, "CONFIRMED").First(&ord).Error; err == nil {
			cancelledOrd, err := s.CancelOrder(ord.ID, "ลูกค้าขอยกเลิกคำสั่งซื้อผ่าน LINE OA")
			if err == nil {
				processedMsg.Status = "CANCELLED"
				_ = s.db.Save(&processedMsg).Error
				return fmt.Sprintf("ยกเลิกใบสั่งซื้อ %s และคืนสต็อกสินค้าเรียบร้อยแล้วครับ\nหากต้องการสั่งซื้อใหม่ สามารถพิมพ์แจ้งในแชทนี้ได้ตลอดเวลาครับ ขอบคุณครับ", cancelledOrd.OrderNumber), nil
			}
		}
	}

	return "ไม่พบรายการคำสั่งซื้อที่ค้างอยู่ของท่านในขณะนี้ครับ หากต้องการสั่งซื้อสินค้าสามารถพิมพ์รายการส่งมาได้เลยครับ", nil
}

// ConfirmCustomerPendingChatFromLine handles when a customer taps "✅ ยืนยันตามนี้" in LINE.
// If all items are in stock, it automatically confirms the order, reserves stock, and returns the invoice + payment instructions.
func (s *OrderService) ConfirmCustomerPendingChatFromLine(senderName, lineUserID string) (string, bool, error) {
	senderName = strings.TrimSpace(senderName)
	lineUserID = strings.TrimSpace(lineUserID)

	var pendingMsg models.ChatMessage
	qPending := s.db.Where("status = ?", "PENDING")
	if lineUserID != "" {
		qPending = qPending.Where("line_user_id = ? OR LOWER(sender_name) = LOWER(?)", lineUserID, senderName)
	} else {
		qPending = qPending.Where("LOWER(sender_name) = LOWER(?)", senderName)
	}
	if err := qPending.Order("created_at DESC, id DESC").First(&pendingMsg).Error; err != nil {
		// Check if already confirmed and waiting for payment
		var procMsg models.ChatMessage
		qProc := s.db.Where("status = ? AND order_number <> ''", "PROCESSED")
		if lineUserID != "" {
			qProc = qProc.Where("line_user_id = ? OR LOWER(sender_name) = LOWER(?)", lineUserID, senderName)
		} else {
			qProc = qProc.Where("LOWER(sender_name) = LOWER(?)", senderName)
		}
		if err2 := qProc.Order("created_at DESC, id DESC").First(&procMsg).Error; err2 == nil {
			var existingOrd models.Order
			if err3 := s.db.Preload("Items").Where("order_number = ?", procMsg.OrderNumber).First(&existingOrd).Error; err3 == nil {
				return FormatLineConfirmedOrderPush(&existingOrd), true, nil
			}
		}
		return "ไม่พบรายการคำสั่งซื้อที่รอยืนยันครับ สามารถพิมพ์รายการสินค้าเพื่อสั่งซื้อใหม่ได้เลยครับ", false, nil
	}

	draft, err := s.ParseChatOrder(pendingMsg.RawText)
	if err != nil || len(draft.Items) == 0 {
		return "รับทราบครับ เจ้าหน้าที่กำลังตรวจสอบรายการสินค้าและสรุปยอดชำระเงินให้สักครู่ครับ", false, nil
	}

	if draft.HasStockWarnings || len(draft.UnmatchedItems) > 0 {
		return "รับทราบการยืนยันครับ เนื่องจากมีบางรายการที่ต้องให้เจ้าหน้าที่ตรวจสอบสต็อก/เทียบสินค้าเพิ่มเติม เจ้าหน้าที่กำลังดำเนินการและส่งยอดชำระเงินให้สักครู่ครับ", false, nil
	}

	itemsInput := make([]ConfirmOrderItemInput, 0, len(draft.Items))
	for _, it := range draft.Items {
		itemsInput = append(itemsInput, ConfirmOrderItemInput{
			ProductID:       it.MatchedProduct.ID,
			Quantity:        it.RequestedQty,
			OriginalRawText: it.OriginalText,
			MatchConfidence: it.MatchConfidence,
		})
	}

	custName := draft.CustomerName
	if custName == "" || strings.Contains(custName, "ลูกค้าสั่งซื้อผ่านแชท") {
		custName = pendingMsg.SenderName
	}

	confirmedOrd, _, err := s.ConfirmOrder(ConfirmOrderRequest{
		IdempotencyKey:    fmt.Sprintf("LINE-CONFIRM-%d", pendingMsg.ID),
		InboxMessageID:    pendingMsg.ID,
		CustomerName:      custName,
		CustomerCompany:   draft.CustomerCompany,
		CustomerPhone:     draft.CustomerPhone,
		ShippingAddress:   draft.ShippingAddress,
		TaxID:             draft.TaxID,
		NeedsTaxInvoice:   draft.NeedsTaxInvoice,
		SourceChannel:     pendingMsg.Channel,
		RawChatText:       pendingMsg.RawText,
		ExtractionEngine:  draft.ExtractionEngine,
		ExtractionLatency: draft.ExtractionLatency,
		PaymentMethod:     "TRANSFER",
		Notes:             strings.TrimSpace(draft.Notes + " [LINE_SELF_CONFIRMED]"),
		Items:             itemsInput,
	})
	if err != nil {
		return "เจ้าหน้าที่กำลังตรวจสอบสต็อกและออกบิลชำระเงินให้สักครู่ครับ", false, nil
	}

	return FormatLineConfirmedOrderPush(confirmedOrd), true, nil
}

// ResolveCustomerPendingStockFromLine handles 1-tap stock resolution actions from LINE Quick Reply buttons:
// - SWAP_SUBSTITUTE: replaces out-of-stock items with their available substitute product
// - ADJUST_AVAILABLE: adjusts requested quantity to available stock
// - REMOVE_OUT_OF_STOCK: removes out-of-stock items from the pending order
func (s *OrderService) ResolveCustomerPendingStockFromLine(senderName, lineUserID, action string) (*ParseOrderResult, string, error) {
	senderName = strings.TrimSpace(senderName)
	lineUserID = strings.TrimSpace(lineUserID)

	var pendingMsg models.ChatMessage
	qPending := s.db.Where("status = ?", "PENDING")
	if lineUserID != "" {
		qPending = qPending.Where("line_user_id = ? OR LOWER(sender_name) = LOWER(?)", lineUserID, senderName)
	} else {
		qPending = qPending.Where("LOWER(sender_name) = LOWER(?)", senderName)
	}
	if err := qPending.Order("created_at DESC, id DESC").First(&pendingMsg).Error; err != nil {
		return nil, "ไม่พบรายการคำสั่งซื้อที่รอดำเนินการครับ", nil
	}

	draft, err := s.ParseChatOrder(pendingMsg.RawText)
	if err != nil || len(draft.Items) == 0 {
		return nil, "ไม่พบรายการสินค้าที่ต้องปรับสต็อกครับ", nil
	}

	var rebuiltLines []string
	if draft.CustomerCompany != "" && draft.CustomerCompany != "ไม่ระบุชื่อบริษัท" {
		rebuiltLines = append(rebuiltLines, fmt.Sprintf("คุณ%s %s โทร %s", strings.TrimPrefix(draft.CustomerName, "คุณ"), draft.CustomerCompany, draft.CustomerPhone))
	}
	if draft.NeedsTaxInvoice {
		if draft.TaxID != "" {
			rebuiltLines = append(rebuiltLines, fmt.Sprintf("ขอใบกำกับภาษี เลขผู้เสียภาษี %s", draft.TaxID))
		} else {
			rebuiltLines = append(rebuiltLines, "ขอใบกำกับภาษี")
		}
	}

	for _, it := range draft.Items {
		if it.StockStatus == "IN_STOCK" {
			rebuiltLines = append(rebuiltLines, fmt.Sprintf("- %s จำนวน %d %s", it.MatchedProduct.SKU, it.RequestedQty, it.MatchedProduct.Unit))
			continue
		}
		switch action {
		case "SWAP_SUBSTITUTE":
			if it.SubstituteProduct != nil {
				qty := it.RequestedQty
				if qty > it.SubstituteProduct.Stock && it.SubstituteProduct.Stock > 0 {
					qty = it.SubstituteProduct.Stock
				}
				rebuiltLines = append(rebuiltLines, fmt.Sprintf("- %s จำนวน %d %s", it.SubstituteProduct.SKU, qty, it.SubstituteProduct.Unit))
			} else if it.AvailableStock > 0 {
				rebuiltLines = append(rebuiltLines, fmt.Sprintf("- %s จำนวน %d %s", it.MatchedProduct.SKU, it.AvailableStock, it.MatchedProduct.Unit))
			}
		case "ADJUST_AVAILABLE":
			if it.AvailableStock > 0 {
				rebuiltLines = append(rebuiltLines, fmt.Sprintf("- %s จำนวน %d %s", it.MatchedProduct.SKU, it.AvailableStock, it.MatchedProduct.Unit))
			}
		case "REMOVE_OUT_OF_STOCK":
			// Skip out-of-stock / insufficient items
		}
	}

	if len(rebuiltLines) == 0 {
		pendingMsg.Status = "CANCELLED"
		_ = s.db.Save(&pendingMsg).Error
		return nil, "เมื่อตัดรายการที่สินค้าหมดออกแล้ว ไม่เหลือรายการอื่นในบิล ระบบจึงยกเลิกรายการที่ค้างให้เรียบร้อยครับ หากต้องการสั่งสินค้าใหม่พิมพ์แจ้งได้เลยครับ 🙏", nil
	}

	pendingMsg.RawText = strings.Join(rebuiltLines, "\n")
	_ = s.db.Save(&pendingMsg).Error

	updatedDraft, err := s.ParseChatOrder(pendingMsg.RawText)
	if err != nil {
		return nil, "อัปเดตรายการเรียบร้อยแล้วครับ", nil
	}
	return updatedDraft, "", nil
}

// GetCustomerOrderStatusSummary returns a formatted status summary of the customer's latest order on LINE.
func (s *OrderService) GetCustomerOrderStatusSummary(senderName, lineUserID string) (string, error) {
	senderName = strings.TrimSpace(senderName)
	lineUserID = strings.TrimSpace(lineUserID)

	// 1. Check latest PROCESSED chat with an order number
	var procMsg models.ChatMessage
	qProc := s.db.Where("order_number <> ''")
	if lineUserID != "" {
		qProc = qProc.Where("line_user_id = ? OR LOWER(sender_name) = LOWER(?)", lineUserID, senderName)
	} else {
		qProc = qProc.Where("LOWER(sender_name) = LOWER(?)", senderName)
	}
	if err := qProc.Order("created_at DESC, id DESC").First(&procMsg).Error; err == nil {
		var ord models.Order
		if err := s.db.Preload("Items").Where("order_number = ?", procMsg.OrderNumber).First(&ord).Error; err == nil {
			payLabel := "รอชำระเงิน"
			switch ord.PaymentStatus {
			case "PAID":
				payLabel = "ชำระเงินเรียบร้อยแล้ว (อยู่ระหว่างจัดส่ง)"
			case "SLIP_UPLOADED":
				payLabel = "แจ้งโอนแล้ว (รอเจ้าหน้าที่ตรวจสอบสลิป)"
			case "CREDIT":
				payLabel = "เครดิตวางบิล 30 วัน (อยู่ระหว่างจัดส่ง)"
			}
			orderStatusLabel := "ยืนยันคำสั่งซื้อแล้ว"
			if ord.Status == "CANCELLED" {
				orderStatusLabel = "ยกเลิกแล้ว"
				payLabel = "-"
			}
			return fmt.Sprintf("[สถานะคำสั่งซื้อล่าสุด]\nเลขที่บิล: %s\nสถานะบิล: %s\nการชำระเงิน: %s\nจำนวนรายการ: %d รายการ\nยอดสุทธิ: ฿%s",
				ord.OrderNumber, orderStatusLabel, payLabel, len(ord.Items), formatMoney(ord.GrandTotal)), nil
		}
	}

	// 2. Check if they have a PENDING chat waiting for confirmation
	var pendMsg models.ChatMessage
	qPend := s.db.Where("status = ?", "PENDING")
	if lineUserID != "" {
		qPend = qPend.Where("line_user_id = ? OR LOWER(sender_name) = LOWER(?)", lineUserID, senderName)
	} else {
		qPend = qPend.Where("LOWER(sender_name) = LOWER(?)", senderName)
	}
	if err := qPend.Order("created_at DESC, id DESC").First(&pendMsg).Error; err == nil {
		return "คำสั่งซื้อของคุณอยู่ระหว่างรอยืนยันรายการครับ (สามารถกดปุ่ม \"ยืนยันคำสั่งซื้อ\" เพื่อออกบิลได้ทันทีครับ)", nil
	}

	return "ยังไม่มีรายการคำสั่งซื้อที่กำลังดำเนินการในขณะนี้ครับ สามารถพิมพ์ชื่อสินค้าและจำนวนเพื่อสั่งซื้อได้เลยครับ", nil
}

// PushDraftSummaryToCustomerLine pushes the latest parsed draft summary for an inbox message to the customer's LINE.
func (s *OrderService) PushDraftSummaryToCustomerLine(inboxID uint) error {
	var msg models.ChatMessage
	if err := s.db.First(&msg, inboxID).Error; err != nil {
		return errors.New("ไม่พบข้อความแชท")
	}
	if strings.TrimSpace(msg.LineUserID) == "" {
		return errors.New("ลูกค้ารายนี้ยังไม่ได้เชื่อมต่อ LINE User ID จึงไม่สามารถส่งข้อความตรงได้")
	}
	draft, err := s.ParseChatOrder(msg.RawText)
	if err != nil {
		return err
	}
	return SendLinePushWithDraft(msg.LineUserID, draft)
}

func (s *OrderService) GetDashboardStats() (*DashboardStats, error) {
	stats := &DashboardStats{}

	s.db.Model(&models.Order{}).Where("status = ?", "CONFIRMED").Count(&stats.TotalOrders)
	s.db.Model(&models.Product{}).Count(&stats.TotalProducts)
	s.db.Model(&models.Product{}).Where("stock > 0 AND stock <= min_stock").Count(&stats.LowStockCount)
	s.db.Model(&models.Product{}).Where("stock <= 0").Count(&stats.OutOfStockCount)

	var orders []models.Order
	s.db.Preload("Items").Where("status = ?", "CONFIRMED").Find(&orders)

	var totalLatency int64
	var confSum float64
	var itemCount int64

	for _, o := range orders {
		stats.TotalRevenue += o.GrandTotal
		totalLatency += o.ExtractionLatency
		for _, item := range o.Items {
			confSum += item.MatchConfidence
			itemCount++
		}
	}

	if len(orders) > 0 {
		stats.AvgLatencyMs = totalLatency / int64(len(orders))
	}
	if itemCount > 0 {
		stats.AvgConfidence = float64(int((confSum/float64(itemCount))*1000+0.5)) / 1000.0
	} else {
		stats.AvgConfidence = 0.97
	}

	// Each automated B2B chat order saves ~7 minutes of manual SKU lookup & ERP entry
	stats.EstimatedMinutesSaved = stats.TotalOrders * 7

	s.db.Order("created_at DESC, id DESC").Limit(50).Find(&stats.RecentMovements)
	return stats, nil
}

// GetRolePermissions returns the granular permission settings for all roles.
func (s *OrderService) GetRolePermissions() ([]models.RolePermission, error) {
	var perms []models.RolePermission
	if err := s.db.Order("role ASC").Find(&perms).Error; err != nil {
		return nil, err
	}
	return perms, nil
}

// GetPermissionsForRole returns effective permissions for a single role.
func (s *OrderService) GetPermissionsForRole(role string) models.RolePermission {
	role = strings.ToUpper(strings.TrimSpace(role))
	if role == "SUPERADMIN" {
		return models.RolePermission{
			Role:               "SUPERADMIN",
			RoleName:           "ผู้บริหารสูงสุด (Superadmin)",
			Description:        "เจ้าของระบบ สิทธิ์เต็มทุกฟังก์ชัน จัดการและกำหนดสิทธิ์ของทุกตำแหน่งได้",
			CanCancelOrders:    true,
			CanManageInventory: true,
			CanConfirmPayment:  true,
			CanExportData:      true,
			UpdatedAt:          time.Now(),
		}
	}
	var perm models.RolePermission
	if err := s.db.Where("UPPER(role) = ?", role).First(&perm).Error; err == nil {
		return perm
	}
	// Fallback safe defaults if not found in db
	return models.RolePermission{
		Role:               role,
		RoleName:           role,
		CanCancelOrders:    false,
		CanManageInventory: false,
		CanConfirmPayment:  false,
		CanExportData:      true,
	}
}

// UpdateRolePermission updates permission toggles for a role (SUPERADMIN only).
func (s *OrderService) UpdateRolePermission(role string, in models.RolePermission) (*models.RolePermission, error) {
	role = strings.ToUpper(strings.TrimSpace(role))
	if role == "SUPERADMIN" {
		return nil, errors.New("ไม่สามารถแก้ไขหรือลดสิทธิ์ของบทบาท SUPERADMIN ได้")
	}
	var existing models.RolePermission
	if err := s.db.Where("UPPER(role) = ?", role).First(&existing).Error; err != nil {
		// Create if not exists
		existing = models.RolePermission{
			Role:        role,
			RoleName:    in.RoleName,
			Description: in.Description,
		}
	}
	existing.CanCancelOrders = in.CanCancelOrders
	existing.CanManageInventory = in.CanManageInventory
	existing.CanConfirmPayment = in.CanConfirmPayment
	existing.CanExportData = in.CanExportData
	existing.UpdatedAt = time.Now()
	if err := s.db.Save(&existing).Error; err != nil {
		return nil, err
	}
	return &existing, nil
}

// HasPermission checks in real-time whether a role has a specific capability.
func (s *OrderService) HasPermission(role, action string) bool {
	role = strings.ToUpper(strings.TrimSpace(role))
	if role == "SUPERADMIN" {
		return true
	}
	var perm models.RolePermission
	if err := s.db.Where("UPPER(role) = ?", role).First(&perm).Error; err != nil {
		return false
	}
	switch action {
	case "cancel_orders":
		return perm.CanCancelOrders
	case "manage_inventory":
		return perm.CanManageInventory
	case "confirm_payment":
		return perm.CanConfirmPayment
	case "export_data":
		return perm.CanExportData
	default:
		return false
	}
}

// GetUsers returns all system users for SuperAdmin overview.
func (s *OrderService) GetUsers() ([]models.User, error) {
	var users []models.User
	if err := s.db.Order("id ASC").Find(&users).Error; err != nil {
		return nil, err
	}
	return users, nil
}

// UpdateUserRole changes a user's assigned role.
func (s *OrderService) UpdateUserRole(userID uint, newRole string) (*models.User, error) {
	newRole = strings.ToUpper(strings.TrimSpace(newRole))
	var user models.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return nil, errors.New("ไม่พบผู้ใช้งานที่ระบุ")
	}
	if user.Role == "SUPERADMIN" && newRole != "SUPERADMIN" {
		var superCount int64
		s.db.Model(&models.User{}).Where("role = ?", "SUPERADMIN").Count(&superCount)
		if superCount <= 1 {
			return nil, errors.New("ไม่สามารถเปลี่ยนบทบาทของ SUPERADMIN คนสุดท้ายได้")
		}
	}
	user.Role = newRole
	if err := s.db.Save(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

// CreateUser allows SuperAdmin to add internal team members.
func (s *OrderService) CreateUser(input RegisterUserInput) (*models.User, error) {
	name := strings.TrimSpace(input.FullName)
	email := strings.ToLower(strings.TrimSpace(input.Email))
	password := strings.TrimSpace(input.Password)

	if name == "" {
		return nil, errors.New("กรุณากรอกชื่อ-นามสกุล")
	}
	if email == "" || !strings.Contains(email, "@") || !strings.Contains(email, ".") {
		return nil, errors.New("กรุณากรอกอีเมลให้ถูกต้อง")
	}
	if len(password) < 6 {
		return nil, errors.New("รหัสผ่านต้องมีความยาวอย่างน้อย 6 ตัวอักษร")
	}

	var count int64
	s.db.Model(&models.User{}).Where("LOWER(email) = ?", email).Count(&count)
	if count > 0 {
		return nil, errors.New("อีเมลนี้ถูกใช้งานในระบบแล้ว")
	}

	role := "STAFF"
	if input.Role != "" {
		upper := strings.ToUpper(strings.TrimSpace(input.Role))
		if upper == "SUPERADMIN" || upper == "ADMIN" || upper == "STAFF" || upper == "VIEWER" {
			role = upper
		}
	}

	hash, err := HashPassword(password)
	if err != nil {
		return nil, fmt.Errorf("เข้ารหัสรหัสผ่านไม่สำเร็จ: %w", err)
	}

	user := models.User{
		Email:        email,
		PasswordHash: hash,
		FullName:     name,
		Role:         role,
	}
	if err := s.db.Create(&user).Error; err != nil {
		return nil, fmt.Errorf("บันทึกผู้ใช้ไม่สำเร็จ: %w", err)
	}
	return &user, nil
}

// DeleteUser deletes an internal team member.
func (s *OrderService) DeleteUser(userID uint, currentUserID uint) error {
	if userID == currentUserID {
		return errors.New("ไม่สามารถลบบัญชีของคุณเองที่กำลังใช้งานอยู่ได้")
	}
	var user models.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return errors.New("ไม่พบผู้ใช้งานที่ต้องการลบ")
	}
	if user.Role == "SUPERADMIN" {
		var superCount int64
		s.db.Model(&models.User{}).Where("role = ?", "SUPERADMIN").Count(&superCount)
		if superCount <= 1 {
			return errors.New("ไม่สามารถลบ Superadmin คนสุดท้ายของระบบได้")
		}
	}
	return s.db.Delete(&user).Error
}

// AuditLogFilter specifies search and pagination options for audit trail retrieval.
type AuditLogFilter struct {
	EntityType string
	UserID     uint
	Search     string
	Limit      int
	Offset     int
}

// LogAudit records an immutable forensic audit log entry.
func (s *OrderService) LogAudit(logEntry models.AuditLog) error {
	if logEntry.CreatedAt.IsZero() {
		logEntry.CreatedAt = time.Now()
	}
	return s.db.Create(&logEntry).Error
}

// GetAuditLogs retrieves audit trail entries matching filter criteria, ordered from newest to oldest.
func (s *OrderService) GetAuditLogs(filter AuditLogFilter) ([]models.AuditLog, int64, error) {
	query := s.db.Model(&models.AuditLog{})

	if filter.EntityType != "" && filter.EntityType != "ALL" {
		query = query.Where("entity_type = ?", filter.EntityType)
	}
	if filter.UserID > 0 {
		query = query.Where("user_id = ?", filter.UserID)
	}
	if filter.Search != "" {
		q := "%" + strings.ToLower(filter.Search) + "%"
		query = query.Where("LOWER(user_name) LIKE ? OR LOWER(user_email) LIKE ? OR LOWER(entity_id) LIKE ? OR LOWER(action_name) LIKE ? OR LOWER(details) LIKE ?", q, q, q, q, q)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	} else if limit > 200 {
		limit = 200
	}

	var logs []models.AuditLog
	err := query.Order("created_at DESC, id DESC").Offset(filter.Offset).Limit(limit).Find(&logs).Error
	return logs, total, err
}
