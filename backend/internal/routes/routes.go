package routes

import (
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/thanawat-c/order-pulse/backend/internal/handlers"
)

func SetupRouter(handler *handlers.APIHandler) *gin.Engine {
	r := gin.Default()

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
		api.GET("/health", handler.HealthCheck)
		api.GET("/stats", handler.GetDashboardStats)

		api.GET("/products", handler.GetProducts)
		api.POST("/products", handler.CreateProduct)
		api.PATCH("/products/:id/stock", handler.AdjustProductStock)
		api.POST("/products/reset-demo", handler.ResetDemoData)

		api.POST("/orders/parse", handler.ParseChatOrder)
		api.POST("/orders/confirm", handler.ConfirmOrder)
		api.GET("/orders", handler.GetOrders)
		api.GET("/orders/:id", handler.GetOrderByID)
		api.POST("/orders/:id/cancel", handler.CancelOrder)

		api.GET("/inbox", handler.GetInboxMessages)
		api.POST("/webhooks/line", handler.HandleLineWebhook)
	}

	return r
}
