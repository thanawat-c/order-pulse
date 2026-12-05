package handlers

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"github.com/gin-gonic/gin"
	"github.com/thanawat-c/order-pulse/backend/internal/models"
	"github.com/thanawat-c/order-pulse/backend/internal/services"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
)

func (h *APIHandler) GetInboxMessages(c *gin.Context) {
	messages, err := h.orderService.GetInboxMessages()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"messages": messages})
}

type updateInboxRequest struct {
	RawText string `json:"raw_text" binding:"required"`
}

func (h *APIHandler) UpdateInboxMessage(c *gin.Context) {
	idVal, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid inbox message id"})
		return
	}
	var req updateInboxRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "กรุณาระบุข้อความแชท"})
		return
	}
	msg, err := h.orderService.UpdateInboxMessage(uint(idVal), req.RawText)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": msg})
}

func (h *APIHandler) CancelInboxMessage(c *gin.Context) {
	idVal, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid inbox message id"})
		return
	}
	msg, err := h.orderService.CancelInboxMessage(uint(idVal))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	h.recordAudit(c, "CLOSE_CHAT", "ปิดงานแชท (ไม่ออกบิล)", "CHAT", msg.SenderName, "ปิดงานแชทของลูกค้า "+msg.SenderName+" (ลูกค้าไม่รับสินค้า/ยกเลิกคำขอ)")
	c.JSON(http.StatusOK, gin.H{"message": msg})
}

func (h *APIHandler) ReopenInboxMessage(c *gin.Context) {
	idVal, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid inbox message id"})
		return
	}
	msg, err := h.orderService.ReopenInboxMessage(uint(idVal))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	h.recordAudit(c, "REOPEN_CHAT", "เปิดแชทกลับมาออกบิล", "CHAT", msg.SenderName, "เปิดแชทของลูกค้า "+msg.SenderName+" กลับมารอดำเนินการออกบิลใหม่")
	c.JSON(http.StatusOK, gin.H{"message": msg})
}

func (h *APIHandler) NotifyDraftToCustomerLine(c *gin.Context) {
	idVal, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid inbox message id"})
		return
	}
	if err := h.orderService.PushDraftSummaryToCustomerLine(uint(idVal)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok", "message": "ส่งสรุปรายการเข้า LINE ลูกค้าเรียบร้อยแล้ว"})
}

// lineWebhookPayload supports both official LINE Messaging API webhook payloads (destination + events[])
// and direct/simulated webhook payloads (sender_name, channel, text).
type lineWebhookPayload struct {
	Destination string `json:"destination"`
	SenderName  string `json:"sender_name"`
	Channel     string `json:"channel"`
	Text        string `json:"text"`
	Events      []struct {
		Type       string `json:"type"`
		ReplyToken string `json:"replyToken"`
		Message    struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"message"`
		Source struct {
			UserID string `json:"userId"`
		} `json:"source"`
	} `json:"events"`
}

func fetchLineDisplayName(userID string) string {
	token := strings.TrimSpace(os.Getenv("LINE_CHANNEL_ACCESS_TOKEN"))
	if token == "" || userID == "" {
		return ""
	}
	req, err := http.NewRequest("GET", "https://api.line.me/v2/bot/profile/"+userID, nil)
	if err != nil {
		return ""
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ""
	}
	var profile struct {
		DisplayName string `json:"displayName"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&profile); err != nil {
		return ""
	}
	return strings.TrimSpace(profile.DisplayName)
}

func (h *APIHandler) HandleLineWebhook(c *gin.Context) {
	bodyBytes, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	// Verify X-Line-Signature if LINE_CHANNEL_SECRET is configured in environment
	channelSecret := strings.TrimSpace(os.Getenv("LINE_CHANNEL_SECRET"))
	signature := c.GetHeader("X-Line-Signature")
	if channelSecret != "" && signature != "" {
		mac := hmac.New(sha256.New, []byte(channelSecret))
		mac.Write(bodyBytes)
		expectedSig := base64.StdEncoding.EncodeToString(mac.Sum(nil))
		if !hmac.Equal([]byte(signature), []byte(expectedSig)) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid X-Line-Signature"})
			return
		}
	}

	var payload lineWebhookPayload
	if err := json.Unmarshal(bodyBytes, &payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON payload"})
		return
	}

	// Support LINE Developers Console "Verify" webhook ping (destination present with empty events: [])
	if payload.Destination != "" && len(payload.Events) == 0 && strings.TrimSpace(payload.Text) == "" {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "verified": true})
		return
	}

	var saved []*models.ChatMessage

	// 1. Official LINE Messaging API format (events array)
	if len(payload.Events) > 0 {
		for _, ev := range payload.Events {
			if ev.Type != "message" {
				continue
			}
			sender := payload.SenderName
			if sender == "" && ev.Source.UserID != "" {
				if displayName := fetchLineDisplayName(ev.Source.UserID); displayName != "" {
					sender = displayName
				} else {
					uid := ev.Source.UserID
					if len(uid) > 6 {
						uid = uid[len(uid)-6:]
					}
					sender = "LINE User (" + uid + ")"
				}
			}

			// Handle bank transfer slip image sent by customer in LINE (message.type == "image")
			if ev.Message.Type == "image" {
				replyText, _ := h.orderService.MarkCustomerOrderSlipUploaded(sender, ev.Source.UserID, "แนบรูปสลิปโอนเงินผ่าน LINE")
				if ev.ReplyToken != "" {
					go func(replyTok, msgText string) {
						_ = services.SendLineReplyMessage(replyTok, msgText, false)
					}(ev.ReplyToken, replyText)
				}
				continue
			}

			if ev.Message.Type == "text" && strings.TrimSpace(ev.Message.Text) != "" {
				// Check if customer tapped "❌ ขอยกเลิกคำสั่งซื้อ" Quick Reply button or typed whole-order cancel on LINE
				if services.IsCustomerWholeOrderCancelText(ev.Message.Text) {
					replyText, _ := h.orderService.CancelCustomerLatestOrderOrChat(sender, ev.Source.UserID)
					if ev.ReplyToken != "" {
						go func(replyTok, msgText string) {
							_ = services.SendLineReplyMessage(replyTok, msgText, false)
						}(ev.ReplyToken, replyText)
					}
					continue
				}

				// Check if customer tapped "💸 แจ้งชำระเงิน/สลิป" or typed "โอนแล้วครับ"
				if services.IsCustomerPaymentNotifyText(ev.Message.Text) {
					replyText, _ := h.orderService.MarkCustomerOrderSlipUploaded(sender, ev.Source.UserID, strings.TrimSpace(ev.Message.Text))
					if ev.ReplyToken != "" {
						go func(replyTok, msgText string) {
							_ = services.SendLineReplyMessage(replyTok, msgText, false)
						}(ev.ReplyToken, replyText)
					}
					continue
				}

				// Check if customer asked to check order/payment status ("🔍 เช็คสถานะบิล")
				if services.IsCustomerStatusCheckText(ev.Message.Text) {
					replyText, _ := h.orderService.GetCustomerOrderStatusSummary(sender, ev.Source.UserID)
					if ev.ReplyToken != "" {
						go func(replyTok, msgText string) {
							_ = services.SendLineReplyMessage(replyTok, msgText, false)
						}(ev.ReplyToken, replyText)
					}
					continue
				}

				// Check if customer tapped a stock-resolution Quick Reply button ("🔄 ใช้สินค้ารุ่นทดแทน", "📦 เอาเท่าที่มีในสต็อก", "✂️ ตัดตัวที่ของหมดออก")
				if action, ok := services.IsCustomerStockResolutionText(ev.Message.Text); ok {
					updatedDraft, fallbackMsg, _ := h.orderService.ResolveCustomerPendingStockFromLine(sender, ev.Source.UserID, action)
					if ev.ReplyToken != "" {
						go func(replyTok string, dr *services.ParseOrderResult, fb string) {
							if dr != nil {
								_ = services.SendLineReplyWithDraft(replyTok, dr)
							} else {
								_ = services.SendLineReplyMessage(replyTok, fb, false)
							}
						}(ev.ReplyToken, updatedDraft, fallbackMsg)
					}
					continue
				}

				// Check if customer tapped "✅ ยืนยันตามนี้" or typed natural confirmation ("ยืนยันครับ", "โอเคครับ", "ตกลง", "คอนเฟิร์ม")
				if services.IsCustomerConfirmOrderText(ev.Message.Text) {
					replyText, isConfirmed, _ := h.orderService.ConfirmCustomerPendingChatFromLine(sender, ev.Source.UserID)
					if ev.ReplyToken != "" {
						go func(replyTok, msgText string, confirmed bool) {
							if confirmed {
								_ = services.SendLineReplyConfirmedOrder(replyTok, msgText)
							} else {
								_ = services.SendLineReplyMessage(replyTok, msgText, false)
							}
						}(ev.ReplyToken, replyText, isConfirmed)
					}
					continue
				}

				trimmedIn := strings.TrimSpace(ev.Message.Text)
				if trimmedIn == "ต้องการสั่งสินค้าเพิ่มครับ" || trimmedIn == "ต้องการสั่งซื้อสินค้ารอบใหม่ครับ" {
					if ev.ReplyToken != "" {
						go func(replyTok string) {
							_ = services.SendLineReplyMessage(replyTok, "พิมพ์ชื่อสินค้าและจำนวนที่ต้องการส่งมาในแชทนี้ได้เลยครับ (เช่น สายแลน 2 เส้น, กระดาษ A4 3 กล่อง)", false)
						}(ev.ReplyToken)
					}
					continue
				}
				if trimmedIn == "ขอใบกำกับภาษีด้วยครับ" {
					_, _ = h.orderService.ReceiveWebhookMessageWithUser(sender, ev.Source.UserID, "LINE OA", trimmedIn)
					if ev.ReplyToken != "" {
						go func(replyTok string) {
							_ = services.SendLineReplyMessage(replyTok, "บันทึกการขอใบกำกับภาษีเรียบร้อยครับ รบกวนพิมพ์ชื่อบริษัท ที่อยู่ และเลขประจำตัวผู้เสียภาษี 13 หลักแจ้งไว้ได้เลยครับ", true)
						}(ev.ReplyToken)
					}
					continue
				}
				if trimmedIn == "ต้องการสอบถามเจ้าหน้าที่ครับ" || trimmedIn == "สอบถามข้อมูลเพิ่มเติมครับ" || trimmedIn == "ติดต่อเจ้าหน้าที่" || trimmedIn == "คุยกับแอดมิน" {
					_, _ = h.orderService.ReceiveWebhookMessageWithUser(sender, ev.Source.UserID, "LINE OA", trimmedIn)
					if ev.ReplyToken != "" {
						go func(replyTok string) {
							_ = services.SendLineReplyMessage(replyTok, "ได้รับเรื่องเรียบร้อยแล้วครับ\nเจ้าหน้าที่แอดมินได้รับข้อความของคุณแล้ว กำลังตรวจสอบและจะเข้ามาดูแลตอบแชทคุณลูกค้าโดยเร็วที่สุดครับ หากมีข้อมูลสินค้าที่ต้องการสอบถาม สามารถพิมพ์ทิ้งไว้ในแชทนี้ได้ตลอดเวลาครับ ขอบคุณครับ", false)
						}(ev.ReplyToken)
					}
					continue
				}

				msg, err := h.orderService.ReceiveWebhookMessageWithUser(sender, ev.Source.UserID, "LINE OA", ev.Message.Text)
				if err == nil {
					saved = append(saved, msg)
					if ev.ReplyToken != "" {
						go func(replyTok, fullRawText string) {
							draft, _ := h.orderService.ParseChatOrder(fullRawText)
							_ = services.SendLineReplyWithDraft(replyTok, draft)
						}(ev.ReplyToken, msg.RawText)
					}
				}
			}
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok", "messages": saved})
		return
	}

	// 2. Direct / Simulated webhook payload
	if strings.TrimSpace(payload.Text) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "กรุณาระบุข้อความแชท (text)"})
		return
	}

	msg, err := h.orderService.ReceiveWebhookMessage(payload.SenderName, payload.Channel, payload.Text)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"status": "ok", "message": msg})
}
