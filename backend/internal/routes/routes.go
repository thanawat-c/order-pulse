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
		"http://127.0.0.1:5173",
		"http://localhost:4173",
		"http://localhost:8080",
	}
	if envOrigins := strings.TrimSpace(os.Getenv("ALLOWED_ORIGINS")); envOrigins != "" {
		for _, o := range strings.Split(envOrigins, ",") {
			if trimmed := strings.TrimSpace(o); trimmed != "" {
				allowedOrigins = append(allowedOrigins, trimmed)
			}
		}
	}

	r.Use(cors.New(cors.Config{
		AllowOrigins:     allowedOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "Idempotency-Key"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: false,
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
			protected.POST("/products", handler.CreateProduct)
			protected.PUT("/products/:id", handler.UpdateProduct)
			protected.PATCH("/products/:id/stock", handler.AdjustProductStock)
			protected.POST("/products/reset-demo", middleware.RequireRole("ADMIN"), handler.ResetDemoData)

			protected.POST("/orders/parse", handler.ParseChatOrder)
			protected.POST("/orders/confirm", handler.ConfirmOrder)
			protected.GET("/orders", handler.GetOrders)
			protected.GET("/orders/:id", handler.GetOrderByID)
			protected.POST("/orders/:id/cancel", handler.CancelOrder)
			protected.PATCH("/orders/:id/payment", handler.UpdateOrderPayment)

			protected.GET("/inbox", handler.GetInboxMessages)
			protected.PUT("/inbox/:id", handler.UpdateInboxMessage)
			protected.POST("/inbox/:id/cancel", handler.CancelInboxMessage)
			protected.POST("/inbox/:id/reopen", handler.ReopenInboxMessage)
			protected.POST("/inbox/:id/notify-draft", handler.NotifyDraftToCustomerLine)
		}
	}

	return r
}
