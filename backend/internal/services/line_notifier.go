package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/thanawat-c/order-pulse/backend/internal/models"
)

var lineHTTPClient = &http.Client{Timeout: 6 * time.Second}

func getLineAccessToken() string {
	return strings.TrimSpace(os.Getenv("LINE_CHANNEL_ACCESS_TOKEN"))
}

// BuildDraftQuickReply dynamically builds context-aware Quick Reply buttons for a draft order:
// - If no items are detected yet (e.g. general greeting), returns helpful guide actions.
// - If stock has issues (out-of-stock or insufficient), surfaces 1-tap resolution buttons ("🔄 ใช้รุ่นทดแทน", "📦 เอาเท่าที่มี", "✂️ ตัดตัวที่หมดออก").
// - If all items are ready in stock, surfaces "✅ ยืนยันตามนี้" as the primary action.
func BuildDraftQuickReply(draft *ParseOrderResult) map[string]any {
	if draft == nil || (len(draft.Items) == 0 && len(draft.UnmatchedItems) == 0) {
		return generalGreetingQuickReply()
	}

	var items []map[string]any

	if draft != nil && draft.HasStockWarnings {
		hasSubstitute := false
		hasPartialStock := false
		for _, it := range draft.Items {
			if it.StockStatus != "IN_STOCK" {
				if it.SubstituteProduct != nil {
					hasSubstitute = true
				}
				if it.AvailableStock > 0 && it.AvailableStock < it.RequestedQty {
					hasPartialStock = true
				}
			}
		}
		if hasSubstitute {
			items = append(items, map[string]any{
				"type": "action",
				"action": map[string]string{
					"type":  "message",
					"label": "ใช้สินค้ารุ่นทดแทน",
					"text":  "รับสินค้ารุ่นทดแทนครับ",
				},
			})
		}
		if hasPartialStock {
			items = append(items, map[string]any{
				"type": "action",
				"action": map[string]string{
					"type":  "message",
					"label": "ปรับตามจำนวนในสต็อก",
					"text":  "รับจำนวนเท่าที่มีในสต็อกครับ",
				},
			})
		}
		items = append(items, map[string]any{
			"type": "action",
			"action": map[string]string{
				"type":  "message",
				"label": "ตัดรายการที่หมดออก",
				"text":  "ตัดรายการที่ของหมดออกครับ",
			},
		})
	} else {
		items = append(items, map[string]any{
			"type": "action",
			"action": map[string]string{
				"type":  "message",
				"label": "ยืนยันคำสั่งซื้อ",
				"text":  "ยืนยันรายการตามนี้ครับ",
			},
		})
	}

	items = append(items,
		map[string]any{
			"type": "action",
			"action": map[string]string{
				"type":  "message",
				"label": "สั่งสินค้าเพิ่ม",
				"text":  "ต้องการสั่งสินค้าเพิ่มครับ",
			},
		},
		map[string]any{
			"type": "action",
			"action": map[string]string{
				"type":  "message",
				"label": "ขอใบกำกับภาษี",
				"text":  "ขอใบกำกับภาษีด้วยครับ",
			},
		},
		map[string]any{
			"type": "action",
			"action": map[string]string{
				"type":  "message",
				"label": "ยกเลิกคำสั่งซื้อ",
				"text":  "ขอยกเลิกคำสั่งซื้อ",
			},
		},
	)

	return map[string]any{"items": items}
}

func generalGreetingQuickReply() map[string]any {
	return map[string]any{
		"items": []map[string]any{
			{
				"type": "action",
				"action": map[string]string{
					"type":  "message",
					"label": "วิธีสั่งซื้อสินค้า",
					"text":  "ต้องการสั่งสินค้าเพิ่มครับ",
				},
			},
			{
				"type": "action",
				"action": map[string]string{
					"type":  "message",
					"label": "ตรวจสอบสถานะคำสั่งซื้อ",
					"text":  "เช็คสถานะคำสั่งซื้อครับ",
				},
			},
			{
				"type": "action",
				"action": map[string]string{
					"type":  "message",
					"label": "ติดต่อเจ้าหน้าที่",
					"text":  "ต้องการสอบถามเจ้าหน้าที่ครับ",
				},
			},
		},
	}
}

func cancelledOrderQuickReply() map[string]any {
	return map[string]any{
		"items": []map[string]any{
			{
				"type": "action",
				"action": map[string]string{
					"type":  "message",
					"label": "สั่งซื้อสินค้าใหม่",
					"text":  "ต้องการสั่งซื้อสินค้ารอบใหม่ครับ",
				},
			},
			{
				"type": "action",
				"action": map[string]string{
					"type":  "message",
					"label": "ติดต่อเจ้าหน้าที่",
					"text":  "ต้องการสอบถามเจ้าหน้าที่ครับ",
				},
			},
			{
				"type": "action",
				"action": map[string]string{
					"type":  "message",
					"label": "ตรวจสอบสถานะคำสั่งซื้อ",
					"text":  "เช็คสถานะคำสั่งซื้อครับ",
				},
			},
		},
	}
}

func confirmedOrderQuickReply() map[string]any {
	return map[string]any{
		"items": []map[string]any{
			{
				"type": "action",
				"action": map[string]string{
					"type":  "message",
					"label": "แจ้งชำระเงิน/สลิป",
					"text":  "แจ้งชำระเงินโอนแล้วครับ",
				},
			},
			{
				"type": "action",
				"action": map[string]string{
					"type":  "message",
					"label": "ตรวจสอบสถานะคำสั่งซื้อ",
					"text":  "เช็คสถานะคำสั่งซื้อครับ",
				},
			},
			{
				"type": "action",
				"action": map[string]string{
					"type":  "message",
					"label": "ขอใบกำกับภาษี",
					"text":  "ขอใบกำกับภาษีด้วยครับ",
				},
			},
			{
				"type": "action",
				"action": map[string]string{
					"type":  "message",
					"label": "ยกเลิกคำสั่งซื้อ",
					"text":  "ขอยกเลิกคำสั่งซื้อ",
				},
			},
		},
	}
}

func postPaymentQuickReply() map[string]any {
	return map[string]any{
		"items": []map[string]any{
			{
				"type": "action",
				"action": map[string]string{
					"type":  "message",
					"label": "ตรวจสอบสถานะคำสั่งซื้อ",
					"text":  "เช็คสถานะคำสั่งซื้อครับ",
				},
			},
			{
				"type": "action",
				"action": map[string]string{
					"type":  "message",
					"label": "สั่งซื้อรอบใหม่",
					"text":  "ต้องการสั่งซื้อสินค้ารอบใหม่ครับ",
				},
			},
		},
	}
}

func sendLineJSON(url string, payload map[string]any) error {
	token := getLineAccessToken()
	if token == "" {
		return nil
	}
	body, _ := json.Marshal(payload)
	req, err := http.NewRequest("POST", url, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := lineHTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return nil
}

// SendLineReplyWithDraft sends a draft summary reply with context-aware Quick Reply buttons based on stock availability.
func SendLineReplyWithDraft(replyToken string, draft *ParseOrderResult) error {
	if strings.TrimSpace(replyToken) == "" {
		return nil
	}
	text := FormatLineDraftReply(draft)
	msgObj := map[string]any{
		"type":       "text",
		"text":       text,
		"quickReply": BuildDraftQuickReply(draft),
	}
	return sendLineJSON("https://api.line.me/v2/bot/message/reply", map[string]any{
		"replyToken": replyToken,
		"messages":   []map[string]any{msgObj},
	})
}

// SendLinePushWithDraft pushes an updated draft order summary from the admin web UI to the customer's LINE.
func SendLinePushWithDraft(lineUserID string, draft *ParseOrderResult) error {
	if strings.TrimSpace(lineUserID) == "" {
		return nil
	}
	text := FormatLineDraftReply(draft)
	msgObj := map[string]any{
		"type":       "text",
		"text":       text,
		"quickReply": BuildDraftQuickReply(draft),
	}
	return sendLineJSON("https://api.line.me/v2/bot/message/push", map[string]any{
		"to":       lineUserID,
		"messages": []map[string]any{msgObj},
	})
}

// SendLineReplyMessage sends an immediate reply to a LINE webhook event using its replyToken.
func SendLineReplyMessage(replyToken, text string, withQuickActions ...bool) error {
	if strings.TrimSpace(replyToken) == "" || strings.TrimSpace(text) == "" {
		return nil
	}
	showActions := true
	if len(withQuickActions) > 0 {
		showActions = withQuickActions[0]
	}
	msgObj := map[string]any{
		"type": "text",
		"text": text,
	}
	if showActions {
		msgObj["quickReply"] = BuildDraftQuickReply(nil)
	} else {
		msgObj["quickReply"] = postPaymentQuickReply()
	}
	return sendLineJSON("https://api.line.me/v2/bot/message/reply", map[string]any{
		"replyToken": replyToken,
		"messages":   []map[string]any{msgObj},
	})
}

// SendLineReplyConfirmedOrder replies with the confirmed invoice and attaches the payment Quick Reply buttons ("💸 แจ้งชำระเงิน/สลิป").
func SendLineReplyConfirmedOrder(replyToken, text string) error {
	if strings.TrimSpace(replyToken) == "" || strings.TrimSpace(text) == "" {
		return nil
	}
	msgObj := map[string]any{
		"type":       "text",
		"text":       text,
		"quickReply": confirmedOrderQuickReply(),
	}
	return sendLineJSON("https://api.line.me/v2/bot/message/reply", map[string]any{
		"replyToken": replyToken,
		"messages":   []map[string]any{msgObj},
	})
}

// SendLinePushCancelledOrder sends a push notification to customer when an order is cancelled,
// with dedicated Quick Reply buttons so the customer is well informed and not confused.
func SendLinePushCancelledOrder(lineUserID, text string) error {
	if strings.TrimSpace(lineUserID) == "" || strings.TrimSpace(text) == "" {
		return nil
	}
	msgObj := map[string]any{
		"type":       "text",
		"text":       text,
		"quickReply": cancelledOrderQuickReply(),
	}
	return sendLineJSON("https://api.line.me/v2/bot/message/push", map[string]any{
		"to":       lineUserID,
		"messages": []map[string]any{msgObj},
	})
}

// SendLinePushMessage sends a proactive push message to a customer's LINE userId (e.g., when order is confirmed or cancelled).
func SendLinePushMessage(lineUserID, text string, withQuickActions ...bool) error {
	if strings.TrimSpace(lineUserID) == "" || strings.TrimSpace(text) == "" {
		return nil
	}
	showActions := false
	if len(withQuickActions) > 0 {
		showActions = withQuickActions[0]
	}
	msgObj := map[string]any{
		"type": "text",
		"text": text,
	}
	if showActions {
		msgObj["quickReply"] = confirmedOrderQuickReply()
	} else {
		msgObj["quickReply"] = postPaymentQuickReply()
	}
	return sendLineJSON("https://api.line.me/v2/bot/message/push", map[string]any{
		"to":       lineUserID,
		"messages": []map[string]any{msgObj},
	})
}

// IsCustomerConfirmOrderText detects when a customer taps "✅ ยืนยันตามนี้" or types natural confirmation in LINE.
func IsCustomerConfirmOrderText(raw string) bool {
	cleaned := strings.ToLower(strings.TrimSpace(raw))
	exactPhrases := []string{
		"ยืนยันรายการตามนี้ครับ",
		"ยืนยันรายการตามนี้ค่ะ",
		"ยืนยันตามนี้ครับ",
		"ยืนยันตามนี้ค่ะ",
		"ยืนยันตามนี้",
		"ยืนยันคำสั่งซื้อ",
		"ยืนยันออเดอร์",
		"ยืนยันครับ",
		"ยืนยันค่ะ",
		"ยืนยัน",
		"เอาตามนี้ครับ",
		"เอาตามนี้ค่ะ",
		"เอาตามนี้เลย",
		"เอาตามนี้",
		"ตกลงตามนี้",
		"ตกลงครับ",
		"ตกลงค่ะ",
		"โอเคตามนี้",
		"โอเคครับ",
		"โอเคค่ะ",
		"คอนเฟิร์มครับ",
		"คอนเฟิร์มค่ะ",
		"คอนเฟิร์ม",
		"confirm",
		"ok ครับ",
		"ok ค่ะ",
		"ok",
	}
	for _, p := range exactPhrases {
		if cleaned == p {
			return true
		}
	}
	return false
}

// IsCustomerStockResolutionText detects when a customer taps one of the stock-resolution Quick Reply buttons on LINE.
func IsCustomerStockResolutionText(raw string) (string, bool) {
	cleaned := strings.ToLower(strings.TrimSpace(raw))
	switch {
	case cleaned == "รับสินค้ารุ่นทดแทนครับ" || strings.Contains(cleaned, "ใช้สินค้ารุ่นทดแทน") || strings.Contains(cleaned, "เอารุ่นทดแทน") || strings.Contains(cleaned, "เอาตัวแทน"):
		return "SWAP_SUBSTITUTE", true
	case cleaned == "รับจำนวนเท่าที่มีในสต็อกครับ" || strings.Contains(cleaned, "เอาเท่าที่มี"):
		return "ADJUST_AVAILABLE", true
	case cleaned == "ตัดรายการที่ของหมดออกครับ" || strings.Contains(cleaned, "ตัดรายการที่ของหมด") || strings.Contains(cleaned, "ตัดตัวที่หมดออก"):
		return "REMOVE_OUT_OF_STOCK", true
	default:
		return "", false
	}
}

// IsCustomerStatusCheckText detects when a customer asks to check their order/payment status in LINE.
func IsCustomerStatusCheckText(raw string) bool {
	cleaned := strings.ToLower(strings.TrimSpace(raw))
	phrases := []string{
		"เช็คสถานะคำสั่งซื้อครับ",
		"เช็คสถานะคำสั่งซื้อ",
		"เช็คสถานะบิล",
		"เช็คสถานะออเดอร์",
		"เช็คสถานะ",
		"สถานะคำสั่งซื้อ",
		"สถานะออเดอร์",
		"สถานะบิล",
		"เช็คบิล",
		"ตามออเดอร์",
	}
	for _, p := range phrases {
		if cleaned == p || strings.HasPrefix(cleaned, p) {
			return true
		}
	}
	return false
}

// IsCustomerWholeOrderCancelText detects when a customer taps the Quick Reply cancel button
// or types a message to cancel their entire order on LINE (e.g. "ขอยกเลิกคำสั่งซื้อ", "ยกเลิกออเดอร์", "ยกเลิกครับ").
func IsCustomerWholeOrderCancelText(raw string) bool {
	cleaned := strings.ToLower(strings.TrimSpace(raw))
	wholeCancelPhrases := []string{
		"ขอยกเลิกคำสั่งซื้อ",
		"ยกเลิกคำสั่งซื้อ",
		"ขอยกเลิกออเดอร์",
		"ยกเลิกออเดอร์",
		"ขอยกเลิกบิล",
		"ยกเลิกบิล",
		"ยกเลิกทั้งหมด",
		"ไม่เอาทั้งหมด",
		"ไม่สั่งแล้ว",
		"ไม่เอาแล้วครับ",
		"ไม่เอาแล้วค่ะ",
		"ขอยกเลิกครับ",
		"ขอยกเลิกค่ะ",
		"ยกเลิกครับ",
		"ยกเลิกค่ะ",
		"ยกเลิก",
		"cancel",
	}
	for _, p := range wholeCancelPhrases {
		if cleaned == p || strings.HasPrefix(cleaned, "ขอยกเลิกคำสั่งซื้อ") || strings.HasPrefix(cleaned, "ยกเลิกคำสั่งซื้อ") || strings.HasPrefix(cleaned, "ยกเลิกออเดอร์") || strings.HasPrefix(cleaned, "ยกเลิกบิล") {
			return true
		}
	}
	return false
}

// FormatMoney formats a numeric amount to Thai Baht currency string (e.g. 1,234.50).
func FormatMoney(val float64) string {
	whole := int64(val)
	cents := int64((val-float64(whole))*100 + 0.5)
	if cents >= 100 {
		whole++
		cents -= 100
	}
	s := fmt.Sprintf("%d", whole)
	var out []byte
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			out = append(out, ',')
		}
		out = append(out, byte(c))
	}
	return fmt.Sprintf("%s.%02d", string(out), cents)
}

func formatMoney(val float64) string {
	return FormatMoney(val)
}

// FormatLineDraftReply builds an automatic acknowledgement reply when a customer sends an order in LINE,
// including real-time stock warnings and substitute suggestions.
func FormatLineDraftReply(draft *ParseOrderResult) string {
	if draft == nil || (len(draft.Items) == 0 && len(draft.UnmatchedItems) == 0) {
		return "สวัสดีครับ ยินดีให้บริการครับ\nสามารถพิมพ์ชื่อสินค้าและจำนวนที่ต้องการสั่งซื้อส่งมาในแชทนี้ได้เลยครับ\n(เช่น: สายแลน Cat6 10 เมตร 2 เส้น, กระดาษ A4 3 กล่อง)"
	}

	var sb strings.Builder
	sb.WriteString("[สรุปรายการสั่งซื้อ]\n")
	sb.WriteString("━━━━━━━━━━━━━━\n")

	for idx, it := range draft.Items {
		sb.WriteString(fmt.Sprintf("%d. %s\n   จำนวน %d %s (฿%s)\n",
			idx+1,
			it.MatchedProduct.Name,
			it.RequestedQty,
			it.MatchedProduct.Unit,
			formatMoney(it.LineTotal),
		))
		if it.StockStatus == "OUT_OF_STOCK" {
			sb.WriteString("   [สินค้าหมดชั่วคราว]\n")
			if it.SubstituteProduct != nil {
				sb.WriteString(fmt.Sprintf("   มีรุ่นทดแทนพร้อมส่ง: %s (฿%s/%s)\n",
					it.SubstituteProduct.Name,
					formatMoney(it.SubstituteProduct.UnitPrice),
					it.SubstituteProduct.Unit,
				))
			}
		} else if it.StockStatus == "INSUFFICIENT_STOCK" {
			sb.WriteString(fmt.Sprintf("   [สต็อกมีเพียง %d %s] (ต้องการ %d %s)\n",
				it.AvailableStock,
				it.MatchedProduct.Unit,
				it.RequestedQty,
				it.MatchedProduct.Unit,
			))
			if it.SubstituteProduct != nil {
				sb.WriteString(fmt.Sprintf("   รุ่นทดแทน: %s (คงเหลือ %d %s)\n",
					it.SubstituteProduct.Name,
					it.SubstituteProduct.Stock,
					it.SubstituteProduct.Unit,
				))
			}
		}
	}

	if len(draft.UnmatchedItems) > 0 {
		sb.WriteString("\nรายการที่รอเจ้าหน้าที่ตรวจสอบเทียบชื่อสินค้า:\n")
		for _, u := range draft.UnmatchedItems {
			sb.WriteString(fmt.Sprintf("• %s\n", u))
		}
	}

	if len(draft.Items) > 0 {
		sb.WriteString("━━━━━━━━━━━━━━\n")
		sb.WriteString(fmt.Sprintf("ยอดรวมเบื้องต้น (รวม VAT 7%%): ฿%s\n", formatMoney(draft.GrandTotal)))
	}

	if draft.HasStockWarnings {
		sb.WriteString("สามารถกดปุ่มด้านล่างเพื่อเลือกใช้รุ่นทดแทน ปรับจำนวนตามสต็อก หรือตัดรายการที่หมดออกได้ครับ")
	} else if len(draft.UnmatchedItems) > 0 {
		sb.WriteString("เจ้าหน้าที่กำลังตรวจสอบรายการเพิ่มเติมสักครู่ครับ")
	} else {
		sb.WriteString("สามารถกดปุ่ม \"ยืนยันคำสั่งซื้อ\" ด้านล่างเพื่อออกบิลและล็อกสต็อกได้ทันทีครับ")
	}
	return sb.String()
}

// FormatLineConfirmedOrderPush builds the confirmation receipt sent to LINE when the order is confirmed.
func FormatLineConfirmedOrderPush(order *models.Order) string {
	if order == nil {
		return ""
	}
	var sb strings.Builder
	sb.WriteString("[ใบยืนยันคำสั่งซื้อ] ล็อกสต็อกสินค้าเรียบร้อยแล้ว\n")
	sb.WriteString(fmt.Sprintf("เลขที่บิล: %s\n", order.OrderNumber))
	sb.WriteString(fmt.Sprintf("ลูกค้า: %s\n", order.CustomerName))
	sb.WriteString("━━━━━━━━━━━━━━\n")
	for idx, it := range order.Items {
		sb.WriteString(fmt.Sprintf("%d. %s\n   %d %s × ฿%s = ฿%s\n",
			idx+1,
			it.ProductName,
			it.Quantity,
			it.Unit,
			formatMoney(it.UnitPrice),
			formatMoney(it.LineTotal),
		))
	}
	sb.WriteString("━━━━━━━━━━━━━━\n")
	sb.WriteString(fmt.Sprintf("ยอดก่อนภาษี: ฿%s\n", formatMoney(order.SubTotal)))
	sb.WriteString(fmt.Sprintf("VAT 7%%: ฿%s\n", formatMoney(order.VatAmount)))
	sb.WriteString(fmt.Sprintf("ยอดสุทธิ: ฿%s\n", formatMoney(order.GrandTotal)))
	sb.WriteString("━━━━━━━━━━━━━━\n")
	if order.PaymentStatus == "CREDIT" || order.PaymentMethod == "CREDIT_30D" {
		sb.WriteString("เงื่อนไขชำระเงิน: เครดิตวางบิล 30 วัน\n")
	} else if order.PaymentMethod == "COD" {
		sb.WriteString("เงื่อนไขชำระเงิน: ชำระเงินปลายทาง (COD)\n")
	} else {
		sb.WriteString("ช่องทางโอนชำระเงิน:\nธ.กสิกรไทย 012-3-45678-9\nบจก. ออเดอร์พัลส์ (เมื่อโอนแล้วสามารถส่งรูปสลิปในแชทนี้ได้เลยครับ)\n")
	}
	return sb.String()
}

// FormatLinePaymentConfirmedPush builds a receipt notification sent to LINE when admin verifies payment.
func FormatLinePaymentConfirmedPush(order *models.Order) string {
	if order == nil {
		return ""
	}
	return fmt.Sprintf("[ใบเสร็จรับเงิน] ได้รับยอดชำระเงินเรียบร้อยแล้วครับ\n━━━━━━━━━━━━━━\nเลขที่บิล: %s\nยอดรับชำระ: ฿%s\nสถานะ: ชำระเงินครบถ้วน (อยู่ระหว่างจัดเตรียมสินค้าเพื่อจัดส่ง)\nทางร้านจะรีบจัดส่งให้คุณลูกค้าโดยเร็วที่สุดครับ ขอบคุณครับ", order.OrderNumber, formatMoney(order.GrandTotal))
}

// FormatLineCancelledOrderPush builds a notification sent to LINE when an order is cancelled.
func FormatLineCancelledOrderPush(order *models.Order, reason string) string {
	if order == nil {
		return ""
	}
	var sb strings.Builder
	sb.WriteString("[แจ้งเตือน] ยกเลิกคำสั่งซื้อ\n")
	sb.WriteString("━━━━━━━━━━━━━━\n")
	sb.WriteString(fmt.Sprintf("เลขที่บิล: %s\n", order.OrderNumber))
	if strings.TrimSpace(order.CustomerCompany) != "" {
		sb.WriteString(fmt.Sprintf("ลูกค้า: %s (%s)\n", order.CustomerName, order.CustomerCompany))
	} else if strings.TrimSpace(order.CustomerName) != "" && order.CustomerName != "ลูกค้าสั่งซื้อผ่านแชท (LINE OA)" {
		sb.WriteString(fmt.Sprintf("ลูกค้า: %s\n", order.CustomerName))
	}
	cleanReason := strings.TrimSpace(reason)
	if cleanReason == "" || cleanReason == "Order Cancelled (Stock Reversed)" {
		cleanReason = "เจ้าหน้าที่ยกเลิกคำสั่งซื้อและคืนสต็อกสินค้า"
	}
	sb.WriteString(fmt.Sprintf("เหตุผล: %s\n", cleanReason))
	sb.WriteString("━━━━━━━━━━━━━━\n")
	sb.WriteString("ทางร้านได้ทำการยกเลิกบิลและคืนสต็อกสินค้าเรียบร้อยแล้วครับ\n")
	sb.WriteString("หากคุณลูกค้าต้องการเปลี่ยนรายการ หรือสั่งซื้อสินค้าใหม่ สามารถพิมพ์แจ้งเจ้าหน้าที่ในแชทนี้ได้ตลอดเวลาครับ ขอบคุณครับ")
	return sb.String()
}

// IsCustomerPaymentNotifyText detects when a customer notifies payment or transfer in LINE.
func IsCustomerPaymentNotifyText(raw string) bool {
	cleaned := strings.ToLower(strings.TrimSpace(raw))
	keywords := []string{
		"แจ้งชำระเงิน", "แจ้งโอน", "โอนแล้ว", "โอนเงินแล้ว", "จ่ายแล้ว", "ส่งสลิป", "แนบสลิป",
	}
	for _, kw := range keywords {
		if strings.Contains(cleaned, kw) {
			return true
		}
	}
	return false
}
