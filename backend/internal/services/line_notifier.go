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

func draftOrderQuickReply() map[string]any {
	return map[string]any{
		"items": []map[string]any{
			{
				"type": "action",
				"action": map[string]string{
					"type":  "message",
					"label": "✅ ยืนยันตามนี้",
					"text":  "ยืนยันรายการตามนี้ครับ",
				},
			},
			{
				"type": "action",
				"action": map[string]string{
					"type":  "message",
					"label": "➕ สั่งสินค้าเพิ่ม",
					"text":  "ต้องการสั่งสินค้าเพิ่มครับ",
				},
			},
			{
				"type": "action",
				"action": map[string]string{
					"type":  "message",
					"label": "🧾 ขอใบกำกับภาษี",
					"text":  "ขอใบกำกับภาษีด้วยครับ",
				},
			},
			{
				"type": "action",
				"action": map[string]string{
					"type":  "message",
					"label": "❌ ขอยกเลิกออเดอร์",
					"text":  "ขอยกเลิกคำสั่งซื้อ",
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
					"label": "💸 แจ้งชำระเงิน/สลิป",
					"text":  "แจ้งชำระเงินโอนแล้วครับ",
				},
			},
			{
				"type": "action",
				"action": map[string]string{
					"type":  "message",
					"label": "🧾 ขอใบกำกับภาษี",
					"text":  "ขอใบกำกับภาษีด้วยครับ",
				},
			},
			{
				"type": "action",
				"action": map[string]string{
					"type":  "message",
					"label": "📦 สั่งซื้อรอบใหม่",
					"text":  "ต้องการสั่งซื้อสินค้ารอบใหม่ครับ",
				},
			},
			{
				"type": "action",
				"action": map[string]string{
					"type":  "message",
					"label": "❌ ขอยกเลิกบิลนี้",
					"text":  "ขอยกเลิกคำสั่งซื้อ",
				},
			},
		},
	}
}

// SendLineReplyMessage sends an immediate reply to a LINE webhook event using its replyToken,
// attaching balanced Quick Reply action buttons for the customer.
func SendLineReplyMessage(replyToken, text string, withQuickActions ...bool) error {
	token := getLineAccessToken()
	if token == "" || strings.TrimSpace(replyToken) == "" || strings.TrimSpace(text) == "" {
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
		msgObj["quickReply"] = draftOrderQuickReply()
	}

	payload := map[string]any{
		"replyToken": replyToken,
		"messages":   []map[string]any{msgObj},
	}
	body, _ := json.Marshal(payload)
	req, err := http.NewRequest("POST", "https://api.line.me/v2/bot/message/reply", bytes.NewReader(body))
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

// SendLinePushMessage sends a proactive push message to a customer's LINE userId (e.g., when order is confirmed or cancelled).

// SendLineReplyConfirmedOrder replies with the confirmed invoice and attaches the payment Quick Reply buttons ("💸 แจ้งชำระเงิน/สลิป").
func SendLineReplyConfirmedOrder(replyToken, text string) error {
	token := getLineAccessToken()
	if token == "" || strings.TrimSpace(replyToken) == "" || strings.TrimSpace(text) == "" {
		return nil
	}

	msgObj := map[string]any{
		"type":       "text",
		"text":       text,
		"quickReply": confirmedOrderQuickReply(),
	}
	payload := map[string]any{
		"replyToken": replyToken,
		"messages":   []map[string]any{msgObj},
	}
	body, _ := json.Marshal(payload)
	req, err := http.NewRequest("POST", "https://api.line.me/v2/bot/message/reply", bytes.NewReader(body))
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

// SendLinePushMessage sends a proactive push message to a customer's LINE userId (e.g., when order is confirmed or cancelled).
func SendLinePushMessage(lineUserID, text string, withQuickActions ...bool) error {
	token := getLineAccessToken()
	if token == "" || strings.TrimSpace(lineUserID) == "" || strings.TrimSpace(text) == "" {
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
	}

	payload := map[string]any{
		"to":       lineUserID,
		"messages": []map[string]any{msgObj},
	}
	body, _ := json.Marshal(payload)
	req, err := http.NewRequest("POST", "https://api.line.me/v2/bot/message/push", bytes.NewReader(body))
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

// SendLinePushMessage sends a proactive push message to a customer's LINE userId (e.g., when order is confirmed or cancelled).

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

func formatMoney(val float64) string {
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

// FormatLineDraftReply builds an automatic acknowledgement reply when a customer sends an order in LINE.
func FormatLineDraftReply(draft *ParseOrderResult) string {
	if draft == nil || (len(draft.Items) == 0 && len(draft.UnmatchedItems) == 0) {
		return "รับข้อความของคุณเรียบร้อยแล้วครับ เจ้าหน้าที่กำลังตรวจสอบรายการให้สักครู่ครับ"
	}

	var sb strings.Builder
	sb.WriteString("📋 รับรายการสั่งซื้อเรียบร้อยแล้วครับ\n")
	sb.WriteString("━━━━━━━━━━━━━━\n")

	for idx, it := range draft.Items {
		sb.WriteString(fmt.Sprintf("%d. %s\n   จำนวน %d %s (฿%s)\n",
			idx+1,
			it.MatchedProduct.Name,
			it.RequestedQty,
			it.MatchedProduct.Unit,
			formatMoney(it.LineTotal),
		))
	}

	if len(draft.UnmatchedItems) > 0 {
		sb.WriteString("\nรายการที่รอเจ้าหน้าที่ตรวจสอบเพิ่มเติม:\n")
		for _, u := range draft.UnmatchedItems {
			sb.WriteString(fmt.Sprintf("• %s\n", u))
		}
	}

	if len(draft.Items) > 0 {
		sb.WriteString("━━━━━━━━━━━━━━\n")
		sb.WriteString(fmt.Sprintf("ยอดรวมเบื้องต้น (รวม VAT 7%%): ฿%s\n", formatMoney(draft.GrandTotal)))
	}
	sb.WriteString("⏳ เจ้าหน้าที่กำลังตรวจสอบสต็อกและยืนยันบิลให้สักครู่ครับ")
	return sb.String()
}

// FormatLineConfirmedOrderPush builds the confirmation receipt sent to LINE when the admin confirms the order.
func FormatLineConfirmedOrderPush(order *models.Order) string {
	if order == nil {
		return ""
	}
	var sb strings.Builder
	sb.WriteString("✅ ยืนยันคำสั่งซื้อเรียบร้อยแล้ว\n")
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
		sb.WriteString("💳 เงื่อนไขชำระเงิน: เครดิตวางบิล 30 วัน\n")
	} else if order.PaymentMethod == "COD" {
		sb.WriteString("🚚 เงื่อนไขชำระเงิน: ชำระเงินปลายทาง (COD)\n")
	} else {
		sb.WriteString("🏦 ช่องทางโอนชำระเงิน:\nธ.กสิกรไทย 012-3-45678-9\nบจก. ออเดอร์พัลส์ (เมื่อโอนแล้วส่งรูปสลิปในแชทนี้ได้เลยครับ)\n")
	}
	return sb.String()
}

// FormatLinePaymentConfirmedPush builds a receipt notification sent to LINE when admin verifies payment.
func FormatLinePaymentConfirmedPush(order *models.Order) string {
	if order == nil {
		return ""
	}
	return fmt.Sprintf("💚 ตรวจสอบยอดชำระเงินเรียบร้อยแล้ว\nเลขที่บิล: %s\nยอดรับชำระ: ฿%s\nสถานะ: ชำระเงินครบถ้วน (กำลังจัดส่งสินค้า)\nขอบคุณที่ใช้บริการครับ 🙏", order.OrderNumber, formatMoney(order.GrandTotal))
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

// FormatLineCancelledOrderPush builds a notification sent to LINE when an order is cancelled.
func FormatLineCancelledOrderPush(order *models.Order, reason string) string {
	if order == nil {
		return ""
	}
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("❌ แจ้งยกเลิกคำสั่งซื้อ %s\n", order.OrderNumber))
	if strings.TrimSpace(reason) != "" {
		sb.WriteString(fmt.Sprintf("สาเหตุ: %s\n", reason))
	}
	sb.WriteString("หากต้องการสั่งซื้อรายการใหม่ สามารถพิมพ์แจ้งในแชทนี้ได้เลยครับ")
	return sb.String()
}

