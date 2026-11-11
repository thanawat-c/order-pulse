package middleware

import (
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
		c.Set("user_role", claims.Role)
		c.Next()
	}
}

type ipAttempt struct {
	count     int
	resetTime time.Time
}

// LoginRateLimiter protects the login endpoint against brute-force password guessing attacks.
func LoginRateLimiter(maxAttempts int, window time.Duration) gin.HandlerFunc {
	var mu sync.Mutex
	visitors := make(map[string]*ipAttempt)

	return func(c *gin.Context) {
		ip := c.ClientIP()
		now := time.Now()

		mu.Lock()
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
				"error": "พยายามเข้าสู่ระบบเกินจำนวนครั้งที่กำหนด กรุณารอสักครู่แล้วลองใหม่",
				"code":  "RATE_LIMITED",
			})
			return
		}
		mu.Unlock()
		c.Next()
	}
}
