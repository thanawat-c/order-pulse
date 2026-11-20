package handlers

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/thanawat-c/order-pulse/backend/internal/models"
	"github.com/thanawat-c/order-pulse/backend/internal/services"
)

type APIHandler struct {
	orderService *services.OrderService
}

func NewAPIHandler(orderService *services.OrderService) *APIHandler {
	return &APIHandler{
		orderService: orderService,
	}
}

func (h *APIHandler) OrderService() *services.OrderService {
	return h.orderService
}

func (h *APIHandler) recordAudit(c *gin.Context, action, actionName, entityType, entityID, details string) {
	var uid uint
	if v, ok := c.Get("user_id"); ok {
		if id, isUint := v.(uint); isUint {
			uid = id
		}
	}
	userEmail, _ := c.Get("user_email")
	userRole, _ := c.Get("user_role")
	userFullName, _ := c.Get("user_full_name")

	nameStr, _ := userFullName.(string)
	if nameStr == "" {
		nameStr, _ = userEmail.(string)
	}
	if nameStr == "" {
		nameStr = "System"
	}
	emailStr, _ := userEmail.(string)
	roleStr, _ := userRole.(string)
	if roleStr == "" {
		roleStr = "STAFF"
	}

	_ = h.orderService.LogAudit(models.AuditLog{
		UserID:     uid,
		UserName:   nameStr,
		UserEmail:  emailStr,
		UserRole:   roleStr,
		Action:     action,
		ActionName: actionName,
		EntityType: entityType,
		EntityID:   entityID,
		Details:    details,
		IPAddress:  c.ClientIP(),
	})
}

func formatMoney(val float64) string {
	return services.FormatMoney(val)
}

func (h *APIHandler) HealthCheck(c *gin.Context) {
	driver, err := h.orderService.DBHealth()
	dbStatus := "connected"
	httpStatus := http.StatusOK
	if err != nil {
		dbStatus = "disconnected: " + err.Error()
		httpStatus = http.StatusServiceUnavailable
	}
	c.JSON(httpStatus, gin.H{
		"status":    "healthy",
		"service":   "orderpulse-backend",
		"version":   "1.0.0",
		"database":  dbStatus,
		"db_driver": driver,
	})
}

func (h *APIHandler) GetDashboardStats(c *gin.Context) {
	stats, err := h.orderService.GetDashboardStats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, stats)
}

func (h *APIHandler) GetProducts(c *gin.Context) {
	search := c.Query("search")
	category := c.Query("category")
	products, err := h.orderService.GetProducts(search, category)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"products": products})
}

func (h *APIHandler) CreateProduct(c *gin.Context) {
	var req services.CreateProductInput
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "กรุณาระบุชื่อสินค้าและราคาต่อหน่วยให้ถูกต้อง"})
		return
	}
	prod, err := h.orderService.CreateProduct(req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	h.recordAudit(c, "CREATE_PRODUCT", "เพิ่มสินค้าใหม่", "PRODUCT", prod.SKU, "สร้างสินค้าใหม่ SKU: "+prod.SKU+" ("+prod.Name+") ราคา: ฿"+formatMoney(prod.UnitPrice))
	c.JSON(http.StatusCreated, gin.H{"product": prod})
}

func (h *APIHandler) UpdateProduct(c *gin.Context) {
	idVal, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product id"})
		return
	}
	var req services.CreateProductInput
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "กรุณาระบุข้อมูลสินค้าให้ถูกต้อง"})
		return
	}
	prod, err := h.orderService.UpdateProduct(uint(idVal), req)
	if err != nil {
		if errors.Is(err, services.ErrProductNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	h.recordAudit(c, "UPDATE_PRODUCT", "แก้ไขข้อมูลสินค้า", "PRODUCT", prod.SKU, "แก้ไขข้อมูลสินค้า SKU: "+prod.SKU+" ("+prod.Name+") ราคา: ฿"+formatMoney(prod.UnitPrice))
	c.JSON(http.StatusOK, gin.H{"product": prod})
}

type restockRequest struct {
	Quantity    int     `json:"quantity"`
	AddQuantity int     `json:"add_quantity"` // backward compatibility
	CostPrice   float64 `json:"cost_price"`
	Supplier    string  `json:"supplier"`
	PONumber    string  `json:"po_number"`
	BatchNo     string  `json:"batch_no"`
	Inspector   string  `json:"inspector"`
	Reason      string  `json:"reason"`
}

func (h *APIHandler) AdjustProductStock(c *gin.Context) {
	idVal, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product id"})
		return
	}

	var req restockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	qty := req.Quantity
	if qty == 0 && req.AddQuantity != 0 {
		qty = req.AddQuantity
	}
	if qty == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "กรุณาระบุจำนวนสินค้าที่ต้องการรับเข้าหรือปรับยอด"})
		return
	}

	product, err := h.orderService.AdjustProductStock(uint(idVal), services.RestockInput{
		Quantity:  qty,
		CostPrice: req.CostPrice,
		Supplier:  req.Supplier,
		PONumber:  req.PONumber,
		BatchNo:   req.BatchNo,
		Inspector: req.Inspector,
		Reason:    req.Reason,
	})
	if err != nil {
		if errors.Is(err, services.ErrProductNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	h.recordAudit(c, "RESTOCK_INVENTORY", "รับสต็อกสินค้าเข้าคลัง", "INVENTORY", product.SKU, "รับเข้าคลัง SKU: "+product.SKU+" ("+product.Name+") จำนวน +"+strconv.Itoa(qty)+" "+product.Unit+" (สต็อกคงเหลือ: "+strconv.Itoa(product.Stock)+") โดย "+req.Inspector)
	c.JSON(http.StatusOK, gin.H{"product": product})
}

type parseOrderRequest struct {
	RawChatText string `json:"raw_chat_text" binding:"required"`
}

func (h *APIHandler) ParseChatOrder(c *gin.Context) {
	var req parseOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "กรุณาระบุข้อความแชทของลูกค้า (raw_chat_text)"})
		return
	}

	result, err := h.orderService.ParseChatOrder(req.RawChatText)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}

func (h *APIHandler) ConfirmOrder(c *gin.Context) {
	var req services.ConfirmOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Support Idempotency-Key HTTP header as well as JSON field
	if headerKey := c.GetHeader("Idempotency-Key"); headerKey != "" && req.IdempotencyKey == "" {
		req.IdempotencyKey = headerKey
	}

	order, idempotentHit, err := h.orderService.ConfirmOrder(req)
	if err != nil {
		if errors.Is(err, services.ErrInsufficientStock) {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error(), "code": "INSUFFICIENT_STOCK"})
			return
		}
		if errors.Is(err, services.ErrChatAlreadyBilled) {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error(), "code": "CHAT_ALREADY_BILLED"})
			return
		}
		if errors.Is(err, services.ErrProductNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	status := http.StatusCreated
	if idempotentHit {
		status = http.StatusOK
	} else {
		h.recordAudit(c, "CONFIRM_ORDER", "ยืนยันและออกบิลคำสั่งซื้อ", "ORDER", order.OrderNumber, "ยืนยันคำสั่งซื้อ "+order.OrderNumber+" ลูกค้า: "+order.CustomerName+" ยอดสุทธิ ฿"+formatMoney(order.GrandTotal)+" (ตัดสต็อก "+strconv.Itoa(len(order.Items))+" รายการ)")
	}
	c.JSON(status, gin.H{
		"order":          order,
		"idempotent_hit": idempotentHit,
	})
}

func (h *APIHandler) GetOrders(c *gin.Context) {
	orders, err := h.orderService.GetOrders()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"orders": orders})
}

func (h *APIHandler) GetOrderByID(c *gin.Context) {
	idVal, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid order id"})
		return
	}
	order, err := h.orderService.GetOrderByID(uint(idVal))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "order not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"order": order})
}

type cancelOrderRequest struct {
	Reason string `json:"reason"`
}

func (h *APIHandler) CancelOrder(c *gin.Context) {
	idVal, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid order id"})
		return
	}

	var req cancelOrderRequest
	_ = c.ShouldBindJSON(&req)

	order, err := h.orderService.CancelOrder(uint(idVal), req.Reason)
	if err != nil {
		if errors.Is(err, services.ErrOrderNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		if errors.Is(err, services.ErrOrderAlreadyCancelled) {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error(), "code": "ORDER_ALREADY_CANCELLED"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	h.recordAudit(c, "CANCEL_ORDER", "ยกเลิกคำสั่งซื้อ & คืนสต็อก", "ORDER", order.OrderNumber, "ยกเลิกใบสั่งซื้อ "+order.OrderNumber+" (เหตุผล: "+req.Reason+") และคืนสต็อกสินค้าเรียบร้อยแล้ว")
	c.JSON(http.StatusOK, gin.H{"order": order})
}

type updatePaymentRequest struct {
	PaymentStatus string `json:"payment_status" binding:"required"`
	PaymentMethod string `json:"payment_method"`
	PaymentRef    string `json:"payment_ref"`
}

func (h *APIHandler) UpdateOrderPayment(c *gin.Context) {
	idVal, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid order id"})
		return
	}
	var req updatePaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "กรุณาระบุสถานะการชำระเงิน"})
		return
	}
	order, err := h.orderService.UpdateOrderPayment(uint(idVal), req.PaymentStatus, req.PaymentMethod, req.PaymentRef)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	h.recordAudit(c, "CONFIRM_PAYMENT", "ยืนยันรับชำระเงิน", "ORDER", order.OrderNumber, "บันทึกการชำระเงินใบสั่งซื้อ "+order.OrderNumber+" สถานะ: "+order.PaymentStatus+" ยอดเงิน ฿"+formatMoney(order.GrandTotal))
	c.JSON(http.StatusOK, gin.H{"order": order})
}

func (h *APIHandler) ResetDemoData(c *gin.Context) {
	if err := h.orderService.ResetDemoData(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "รีเซ็ตข้อมูลสินค้าและออเดอร์ตัวอย่างกลับสู่ค่าเริ่มต้นเรียบร้อยแล้ว"})
}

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

type loginRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type registerRequest struct {
	FullName string `json:"full_name" binding:"required"`
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
	Role     string `json:"role"`
}

func (h *APIHandler) Register(c *gin.Context) {
	var req registerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "กรุณากรอกชื่อ-นามสกุล อีเมล และรหัสผ่านให้ครบถ้วน"})
		return
	}

	user, token, exp, err := h.orderService.RegisterUser(services.RegisterUserInput{
		FullName: req.FullName,
		Email:    req.Email,
		Password: req.Password,
		Role:     req.Role,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	perms := h.orderService.GetPermissionsForRole(user.Role)
	c.JSON(http.StatusCreated, gin.H{
		"token":       token,
		"expires_at":  exp,
		"user":        user,
		"permissions": perms,
	})
}

func (h *APIHandler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "กรุณากรอกอีเมลและรหัสผ่านให้ครบถ้วน"})
		return
	}

	user, token, exp, err := h.orderService.AuthenticateUser(req.Email, req.Password)
	if err != nil {
		if errors.Is(err, services.ErrInvalidCredentials) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error(), "code": "INVALID_CREDENTIALS"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "เกิดข้อผิดพลาดในการเข้าสู่ระบบ"})
		return
	}

	perms := h.orderService.GetPermissionsForRole(user.Role)
	_ = h.orderService.LogAudit(models.AuditLog{
		UserID:     user.ID,
		UserName:   user.FullName,
		UserEmail:  user.Email,
		UserRole:   user.Role,
		Action:     "LOGIN",
		ActionName: "เข้าสู่ระบบ",
		EntityType: "AUTH",
		EntityID:   user.Email,
		Details:    "ผู้ใช้งาน " + user.FullName + " (" + user.Role + ") เข้าสู่ระบบสำเร็จผ่านเว็บเบราว์เซอร์",
		IPAddress:  c.ClientIP(),
	})
	c.JSON(http.StatusOK, gin.H{
		"token":       token,
		"expires_at":  exp,
		"user":        user,
		"permissions": perms,
	})
}

func (h *APIHandler) GetCurrentUser(c *gin.Context) {
	uidVal, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	user, err := h.orderService.GetUserByID(uidVal.(uint))
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "ไม่พบข้อมูลผู้ใช้งาน"})
		return
	}
	perms := h.orderService.GetPermissionsForRole(user.Role)
	c.JSON(http.StatusOK, gin.H{
		"user":        user,
		"permissions": perms,
	})
}

func (h *APIHandler) GetRolePermissions(c *gin.Context) {
	perms, err := h.orderService.GetRolePermissions()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"permissions": perms})
}

func (h *APIHandler) UpdateRolePermission(c *gin.Context) {
	role := c.Param("role")
	var req models.RolePermission
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	updated, err := h.orderService.UpdateRolePermission(role, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	h.recordAudit(c, "UPDATE_PERMISSION", "ปรับการตั้งค่าสิทธิ์", "PERMISSION", role, "บันทึกการตั้งค่าสิทธิ์สำหรับบทบาท "+role)
	c.JSON(http.StatusOK, gin.H{"permission": updated})
}

func (h *APIHandler) GetUsers(c *gin.Context) {
	users, err := h.orderService.GetUsers()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"users": users})
}

type updateUserRoleRequest struct {
	Role string `json:"role" binding:"required"`
}

func (h *APIHandler) UpdateUserRole(c *gin.Context) {
	idVal, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}
	var req updateUserRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	updated, err := h.orderService.UpdateUserRole(uint(idVal), req.Role)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	h.recordAudit(c, "UPDATE_USER_ROLE", "เปลี่ยนบทบาทผู้ใช้", "USER", updated.Email, "เปลี่ยนบทบาทของ "+updated.FullName+" ("+updated.Email+") เป็น "+req.Role)
	c.JSON(http.StatusOK, gin.H{"user": updated})
}

type createUserRequest struct {
	FullName string `json:"full_name" binding:"required"`
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
	Role     string `json:"role" binding:"required"`
}

func (h *APIHandler) CreateUser(c *gin.Context) {
	var req createUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "กรุณากรอกข้อมูลให้ครบถ้วน: ชื่อ, อีเมล, รหัสผ่าน, ตำแหน่ง"})
		return
	}

	user, err := h.orderService.CreateUser(services.RegisterUserInput{
		FullName: req.FullName,
		Email:    req.Email,
		Password: req.Password,
		Role:     req.Role,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	h.recordAudit(c, "CREATE_USER", "สร้างบัญชีผู้ใช้ใหม่", "USER", user.Email, "สร้างบัญชีผู้ใช้งานใหม่: "+user.FullName+" ("+user.Email+") บทบาท: "+user.Role)
	c.JSON(http.StatusCreated, gin.H{"user": user})
}

func (h *APIHandler) DeleteUser(c *gin.Context) {
	idVal, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}
	currentUID, _ := c.Get("user_id")
	var currUID uint
	if currentUID != nil {
		currUID = currentUID.(uint)
	}

	if err := h.orderService.DeleteUser(uint(idVal), currUID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	h.recordAudit(c, "DELETE_USER", "ลบบัญชีผู้ใช้งาน", "USER", strconv.FormatUint(idVal, 10), "ลบบัญชีผู้ใช้ ID: "+strconv.FormatUint(idVal, 10)+" ออกจากระบบ")
	c.JSON(http.StatusOK, gin.H{"message": "ลบผู้ใช้งานเรียบร้อยแล้ว"})
}

func (h *APIHandler) GetAuditLogs(c *gin.Context) {
	entityType := strings.TrimSpace(c.Query("entity_type"))
	search := strings.TrimSpace(c.Query("search"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	logs, total, err := h.orderService.GetAuditLogs(services.AuditLogFilter{
		EntityType: entityType,
		Search:     search,
		Limit:      limit,
		Offset:     offset,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "ไม่สามารถดึงบันทึกกิจกรรมได้: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"logs":   logs,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}
