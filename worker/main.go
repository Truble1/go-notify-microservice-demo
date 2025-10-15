package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"notification-demo/worker/config"
	"notification-demo/worker/kafka"
	"notification-demo/worker/processors"

	"github.com/joho/godotenv"
)

func main() {
	// Load .env file - try current directory first, then parent directory
	err := godotenv.Load()
	if err != nil {
		// Try loading from parent directory
		err = godotenv.Load("../.env")
		if err != nil {
			fmt.Println("[Worker] No .env file found, using system environment variables")
		} else {
			fmt.Println("[Worker] Loaded environment variables from ../.env file")
		}
	} else {
		fmt.Println("[Worker] Loaded environment variables from .env file")
	}

	fmt.Println("[Worker] Starting Notification Worker Service")

	// Load configuration
	cfg := config.LoadConfig()

	fmt.Printf("[Worker] Configuration loaded:\n")
	fmt.Printf("[Worker]   Kafka Broker: %s\n", cfg.KafkaBroker)
	fmt.Printf("[Worker]   Consumer Group: %s\n", cfg.ConsumerGroup)

	// Initialize send processor
	processor := processors.NewSendProcessor()

	// Initialize Kafka consumer
	consumer, err := kafka.InitKafkaConsumer(
		cfg.KafkaBroker,
		cfg.ConsumerGroup,
		processor,
	)
	if err != nil {
		log.Fatalf("[Worker] Failed to initialize Kafka consumer: %v", err)
	}
	defer consumer.Close()

	// Create context for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start consumer in a goroutine
	go func() {
		fmt.Println("[Worker] Starting message consumption...")
		if err := consumer.Start(ctx); err != nil {
			log.Printf("[Worker] Consumer error: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	fmt.Println("[Worker] Shutdown signal received, stopping...")
	cancel()

	fmt.Println("[Worker] Worker stopped")
}
