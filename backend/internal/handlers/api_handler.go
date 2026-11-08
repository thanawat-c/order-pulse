package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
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

type restockRequest struct {
	AddQuantity int    `json:"add_quantity" binding:"required"`
	Reason      string `json:"reason"`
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

	product, err := h.orderService.AdjustProductStock(uint(idVal), req.AddQuantity, req.Reason)
	if err != nil {
		if errors.Is(err, services.ErrProductNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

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

	c.JSON(http.StatusOK, gin.H{"order": order})
}

func (h *APIHandler) ResetDemoData(c *gin.Context) {
	if err := h.orderService.ResetDemoData(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "รีเซ็ตข้อมูลสินค้าและออเดอร์ตัวอย่างกลับสู่ค่าเริ่มต้นเรียบร้อยแล้ว"})
}
