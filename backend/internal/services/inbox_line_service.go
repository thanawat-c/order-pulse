package services

import (
	"errors"
	"fmt"
	"github.com/thanawat-c/order-pulse/backend/internal/models"
	"strings"
	"time"
)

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
