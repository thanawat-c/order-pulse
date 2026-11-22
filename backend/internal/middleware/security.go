package middleware

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/thanawat-c/order-pulse/backend/internal/services"
)

// SecurityHeaders attaches standard OWASP defensive HTTP headers to every response.
func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("X-XSS-Protection", "1; mode=block")
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Header("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		c.Header("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'")
		c.Next()
	}
}

// MaxBodySize limits incoming request payload size to prevent memory exhaustion / DoS attacks.
func MaxBodySize(maxBytes int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Body != nil {
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)
		}
		c.Next()
	}
}

// AuthRequired verifies the Bearer JWT token in the Authorization header.
func AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := strings.TrimSpace(c.GetHeader("Authorization"))
		if authHeader == "" || !strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "กรุณาเข้าสู่ระบบก่อนใช้งาน (Unauthorized)",
				"code":  "UNAUTHORIZED",
			})
			return
		}

		tokenStr := strings.TrimSpace(authHeader[7:])
		claims, err := services.VerifyJWT(tokenStr)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": err.Error(),
				"code":  "UNAUTHORIZED",
			})
			return
		}

		c.Set("user_id", claims.Sub)
		c.Set("user_email", claims.Email)
		c.Set("user_full_name", claims.FullName)
		c.Set("user_role", claims.Role)
		c.Next()
	}
}

// RequireRole restricts sensitive endpoints to specific user roles (e.g., ADMIN).
func RequireRole(allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		roleVal, exists := c.Get("user_role")
		if !exists {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"error": "ไม่มีสิทธิ์เข้าถึงส่วนนี้",
				"code":  "FORBIDDEN",
			})
			return
		}
		userRole, _ := roleVal.(string)
		for _, r := range allowedRoles {
			if strings.EqualFold(userRole, r) {
				c.Next()
				return
			}
		}
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
			"error": fmt.Sprintf("บทบาทของคุณ (%s) ไม่มีสิทธิ์ดำเนินการนี้ กรุณาติดต่อผู้จัดการหรือ Superadmin", userRole),
			"code":  "FORBIDDEN",
		})
	}
}

// RequirePermission verifies dynamic role capability configured by SUPERADMIN.
func RequirePermission(orderSvc *services.OrderService, action string) gin.HandlerFunc {
	return func(c *gin.Context) {
		roleVal, exists := c.Get("user_role")
		if !exists {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"code":  "FORBIDDEN",
				"error": "ไม่มีสิทธิ์เข้าถึงส่วนนี้",
			})
			return
		}
		userRole, _ := roleVal.(string)
		if !orderSvc.HasPermission(userRole, action) {
			actionTh := action
			switch action {
			case "cancel_orders":
				actionTh = "ยกเลิกคำสั่งซื้อ"
			case "manage_inventory":
				actionTh = "จัดการคลังสินค้า/ปรับสต็อก"
			case "confirm_payment":
				actionTh = "ยืนยันการรับชำระเงิน"
			case "export_data":
				actionTh = "ส่งออกข้อมูล"
			}
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"code":  "FORBIDDEN",
				"error": fmt.Sprintf("บทบาทของคุณ (%s) ไม่มีสิทธิ์ดำเนินการ %s กรุณาติดต่อผู้จัดการหรือ Superadmin", userRole, actionTh),
			})
			return
		}
		c.Next()
	}
}

type ipAttempt struct {
	count     int
	resetTime time.Time
}

// LoginRateLimiter protects endpoints against brute-force or flood attacks.
func LoginRateLimiter(maxAttempts int, window time.Duration) gin.HandlerFunc {
	var mu sync.Mutex
	visitors := make(map[string]*ipAttempt)

	return func(c *gin.Context) {
		ip := c.ClientIP()
		now := time.Now()

		mu.Lock()
		// Periodic cleanup of expired entries to prevent unbounded map growth
		if len(visitors) > 1000 {
			for k, v := range visitors {
				if now.After(v.resetTime) {
					delete(visitors, k)
				}
			}
		}

		entry, exists := visitors[ip]
		if !exists || now.After(entry.resetTime) {
			visitors[ip] = &ipAttempt{
				count:     1,
				resetTime: now.Add(window),
			}
			mu.Unlock()
			c.Next()
			return
		}

		entry.count++
		if entry.count > maxAttempts {
			mu.Unlock()
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "คำขอเกินจำนวนครั้งที่กำหนด กรุณารอสักครู่แล้วลองใหม่",
				"code":  "RATE_LIMITED",
			})
			return
		}
		mu.Unlock()
		c.Next()
	}
}
