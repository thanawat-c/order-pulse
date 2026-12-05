package handlers

import (
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/thanawat-c/order-pulse/backend/internal/models"
	"github.com/thanawat-c/order-pulse/backend/internal/services"
	"net/http"
	"strconv"
	"strings"
)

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
