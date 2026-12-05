package handlers

import (
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/thanawat-c/order-pulse/backend/internal/services"
	"net/http"
	"strconv"
)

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
