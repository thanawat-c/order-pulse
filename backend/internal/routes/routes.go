package routes

import (
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/thanawat-c/order-pulse/backend/internal/handlers"
	"github.com/thanawat-c/order-pulse/backend/internal/middleware"
)

func SetupRouter(handler *handlers.APIHandler) *gin.Engine {
	r := gin.Default()

	r.Use(middleware.SecurityHeaders())

	r.Use(cors.New(cors.Config{
		AllowAllOrigins:  true,
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "Idempotency-Key"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: false,
		MaxAge:           12 * time.Hour,
	}))

	r.GET("/health", handler.HealthCheck)

	api := r.Group("/api/v1")
	{
		// Public endpoints: Healthcheck, Login (Rate-Limited), and External LINE Webhook
		api.GET("/health", handler.HealthCheck)
		api.POST("/auth/login", middleware.LoginRateLimiter(10, time.Minute), handler.Login)
		api.POST("/webhooks/line", handler.HandleLineWebhook)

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
			protected.POST("/products/reset-demo", handler.ResetDemoData)

			protected.POST("/orders/parse", handler.ParseChatOrder)
			protected.POST("/orders/confirm", handler.ConfirmOrder)
			protected.GET("/orders", handler.GetOrders)
			protected.GET("/orders/:id", handler.GetOrderByID)
			protected.POST("/orders/:id/cancel", handler.CancelOrder)

			protected.GET("/inbox", handler.GetInboxMessages)
		}
	}

	return r
}
