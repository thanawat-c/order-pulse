package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/thanawat-c/order-pulse/backend/internal/models"
	"github.com/thanawat-c/order-pulse/backend/internal/services"
	"net/http"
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

func (h *APIHandler) ResetDemoData(c *gin.Context) {
	if err := h.orderService.ResetDemoData(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "รีเซ็ตข้อมูลสินค้าและออเดอร์ตัวอย่างกลับสู่ค่าเริ่มต้นเรียบร้อยแล้ว"})
}
