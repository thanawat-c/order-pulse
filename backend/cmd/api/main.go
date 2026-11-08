package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/thanawat-c/order-pulse/backend/internal/config"
	"github.com/thanawat-c/order-pulse/backend/internal/handlers"
	"github.com/thanawat-c/order-pulse/backend/internal/routes"
	"github.com/thanawat-c/order-pulse/backend/internal/services"
)

func main() {
	_ = godotenv.Load(".env")
	_ = godotenv.Load("backend/.env")

	db, err := config.ConnectDatabase()
	if err != nil {
		log.Fatalf("❌ Database initialization failed: %v", err)
	}

	aiExtractor := services.NewAIExtractorService()
	orderService := services.NewOrderService(db, aiExtractor)
	apiHandler := handlers.NewAPIHandler(orderService)

	router := routes.SetupRouter(apiHandler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("🚀 OrderPulse Backend API running on http://localhost:%s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("❌ Server failed: %v", err)
	}
}
