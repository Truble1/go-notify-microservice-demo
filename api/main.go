package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"notification-demo/api/config"
	"notification-demo/api/handlers"
	"notification-demo/api/kafka"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env file - try current directory first, then parent directory
	err := godotenv.Load()
	if err != nil {
		// Try loading from parent directory
		err = godotenv.Load("../.env")
		if err != nil {
			fmt.Println("[API] No .env file found, using system environment variables")
		} else {
			fmt.Println("[API] Loaded environment variables from ../.env file")
		}
	} else {
		fmt.Println("[API] Loaded environment variables from .env file")
	}

	fmt.Println("[API] Starting Notification API Service")

	// Load configuration
	cfg := config.LoadConfig()

	// Initialize Kafka producer
	producer, err := kafka.InitKafkaProducer(cfg.KafkaBroker)
	if err != nil {
		log.Fatalf("[API] Failed to initialize Kafka producer: %v", err)
	}
	defer producer.Close()

	// Initialize Gin router
	router := gin.Default()

	// Add health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "healthy",
			"service": "notification-api",
		})
	})

	// Initialize notification handler
	notificationHandler := handlers.NewNotificationHandler(producer)

	// Add notification routes
	router.POST("/notifications", notificationHandler.PostNotification)

	// Setup graceful shutdown
	go func() {
		fmt.Printf("[API] Server starting on port %s\n", cfg.ServerPort)
		fmt.Println("[API] Available endpoints:")
		fmt.Println("[API]   GET  /health")
		fmt.Println("[API]   POST /notifications")

		if err := router.Run(":" + cfg.ServerPort); err != nil {
			log.Fatalf("[API] Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	fmt.Println("[API] Shutting down server...")
	fmt.Println("[API] Server stopped")
}
