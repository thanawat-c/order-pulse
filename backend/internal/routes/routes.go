package routes

import (
	"os"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/thanawat-c/order-pulse/backend/internal/handlers"
	"github.com/thanawat-c/order-pulse/backend/internal/middleware"
)

func SetupRouter(handler *handlers.APIHandler) *gin.Engine {
	r := gin.Default()

	// Disable trusting arbitrary X-Forwarded-For headers from untrusted proxies
	// so rate-limiting IP checks cannot be spoofed.
	_ = r.SetTrustedProxies(nil)

	r.Use(middleware.SecurityHeaders())
	r.Use(middleware.MaxBodySize(1 << 20)) // 1 MB max request body size

	allowedOrigins := []string{
		"http://localhost:5173",
		"http://localhost:5174",
		"http://localhost:5175",
		"http://127.0.0.1:5173",
		"http://127.0.0.1:5174",
		"http://127.0.0.1:5175",
		"http://localhost:4173",
		"http://localhost:8080",
	}
	for _, envKey := range []string{"ALLOWED_ORIGINS", "CORS_ORIGINS"} {
		if envOrigins := strings.TrimSpace(os.Getenv(envKey)); envOrigins != "" {
			for _, o := range strings.Split(envOrigins, ",") {
				if trimmed := strings.TrimSpace(o); trimmed != "" {
					allowedOrigins = append(allowedOrigins, trimmed)
				}
			}
		}
	}

	r.Use(cors.New(cors.Config{
		AllowOriginFunc: func(origin string) bool {
			if origin == "" {
				return true
			}
			// Allow all localhost and 127.0.0.1 origins on any port
			if strings.HasPrefix(origin, "http://localhost:") || origin == "http://localhost" ||
				strings.HasPrefix(origin, "http://127.0.0.1:") || origin == "http://127.0.0.1" ||
				strings.HasPrefix(origin, "https://localhost:") ||
				strings.HasSuffix(origin, ".trycloudflare.com") ||
				strings.HasSuffix(origin, ".loca.lt") {
				return true
			}
			for _, allowed := range allowedOrigins {
				if allowed == "*" || origin == allowed {
					return true
				}
			}
			return false
		},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "Idempotency-Key"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	r.GET("/health", handler.HealthCheck)

	api := r.Group("/api/v1")
	{
		// Public endpoints: Healthcheck, Login (Rate-Limited), and External LINE Webhook (Rate-Limited)
		api.GET("/health", handler.HealthCheck)
		api.POST("/auth/login", middleware.LoginRateLimiter(10, time.Minute), handler.Login)
		api.POST("/webhooks/line", middleware.LoginRateLimiter(60, time.Minute), handler.HandleLineWebhook)

		// Protected Back-Office Endpoints (Requires Bearer JWT Token)
		protected := api.Group("")
		protected.Use(middleware.AuthRequired())
		{
			protected.GET("/auth/me", handler.GetCurrentUser)
			protected.GET("/stats", handler.GetDashboardStats)

			protected.GET("/products", handler.GetProducts)
			protected.POST("/products", middleware.RequirePermission(handler.OrderService(), "manage_inventory"), handler.CreateProduct)
			protected.PUT("/products/:id", middleware.RequirePermission(handler.OrderService(), "manage_inventory"), handler.UpdateProduct)
			protected.PATCH("/products/:id/stock", middleware.RequirePermission(handler.OrderService(), "manage_inventory"), handler.AdjustProductStock)
			protected.POST("/products/reset-demo", middleware.RequireRole("SUPERADMIN"), handler.ResetDemoData)

			protected.POST("/orders/parse", handler.ParseChatOrder)
			protected.POST("/orders/confirm", middleware.RequireRole("SUPERADMIN", "ADMIN", "STAFF"), handler.ConfirmOrder)
			protected.GET("/orders", handler.GetOrders)
			protected.GET("/orders/:id", handler.GetOrderByID)
			protected.POST("/orders/:id/cancel", middleware.RequirePermission(handler.OrderService(), "cancel_orders"), handler.CancelOrder)
			protected.PATCH("/orders/:id/payment", middleware.RequirePermission(handler.OrderService(), "confirm_payment"), handler.UpdateOrderPayment)

			protected.GET("/inbox", handler.GetInboxMessages)
			protected.PUT("/inbox/:id", middleware.RequireRole("SUPERADMIN", "ADMIN", "STAFF"), handler.UpdateInboxMessage)
			protected.POST("/inbox/:id/cancel", middleware.RequireRole("SUPERADMIN", "ADMIN", "STAFF"), handler.CancelInboxMessage)
			protected.POST("/inbox/:id/reopen", middleware.RequireRole("SUPERADMIN", "ADMIN", "STAFF"), handler.ReopenInboxMessage)
			protected.POST("/inbox/:id/notify-draft", middleware.RequireRole("SUPERADMIN", "ADMIN", "STAFF"), handler.NotifyDraftToCustomerLine)

			// Granular Role & Permission Management
			protected.GET("/permissions", handler.GetRolePermissions)
			protected.PUT("/permissions/:role", middleware.RequireRole("SUPERADMIN"), handler.UpdateRolePermission)
			protected.GET("/users", middleware.RequireRole("SUPERADMIN", "ADMIN"), handler.GetUsers)
			protected.POST("/users", middleware.RequireRole("SUPERADMIN"), handler.CreateUser)
			protected.PATCH("/users/:id/role", middleware.RequireRole("SUPERADMIN"), handler.UpdateUserRole)
			protected.DELETE("/users/:id", middleware.RequireRole("SUPERADMIN"), handler.DeleteUser)

			// Activity & Audit Trail Log (Restricted to Superadmin and Manager/Admin)
			protected.GET("/audit-logs", middleware.RequireRole("SUPERADMIN", "ADMIN"), handler.GetAuditLogs)

			// AI Agent Observability Traces (Phase 3)
			protected.GET("/agent/traces", middleware.RequireRole("SUPERADMIN", "ADMIN"), handler.GetAgentTraces)
		}
	}

	return r
}
