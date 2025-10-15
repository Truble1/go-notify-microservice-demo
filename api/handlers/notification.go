package handlers

import (
	"fmt"
	"net/http"
	"time"

	"notification-demo/api/kafka"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// NotificationRequest represents the incoming request structure
type NotificationRequest struct {
	Channel string `json:"channel" binding:"required"` // ex: "email" or "whatsapp"
	To      string `json:"to" binding:"required"`
	Message string `json:"message" binding:"required"`
}

// NotificationResponse represents the response structure
type NotificationResponse struct {
	Status string `json:"status"`
	ID     string `json:"id"`
}

// KafkaProducer interface for dependency injection
type KafkaProducer interface {
	PublishNotification(notification kafka.NotificationMessage) error
	Close() error
}

// NotificationHandler handles notification requests
type NotificationHandler struct {
	producer KafkaProducer
}

// NewNotificationHandler creates a new notification handler
func NewNotificationHandler(producer KafkaProducer) *NotificationHandler {
	return &NotificationHandler{
		producer: producer,
	}
}

// PostNotification handles POST /notifications endpoint
func (h *NotificationHandler) PostNotification(c *gin.Context) {
	var req NotificationRequest

	// Bind and validate JSON request
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request format",
			"details": err.Error(),
		})
		return
	}

	// Generate unique ID for the notification
	notificationID := uuid.New().String()

	// Create notification message
	notification := kafka.NotificationMessage{
		ID:        notificationID,
		Channel:   req.Channel,
		To:        req.To,
		Message:   req.Message,
		Timestamp: time.Now(),
	}

	// Publish to Kafka
	if err := h.producer.PublishNotification(notification); err != nil {
		fmt.Printf("[API] Error publishing notification: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to queue notification",
		})
		return
	}

	fmt.Printf("[API] Notification queued - ID: %s, Channel: %s, To: %s\n",
		notificationID, req.Channel, req.To)

	// Return success response
	response := NotificationResponse{
		Status: "queued",
		ID:     notificationID,
	}

	c.JSON(http.StatusOK, response)
}
