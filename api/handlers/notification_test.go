package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"notification-demo/api/kafka"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

// MockProducer implements a mock Kafka producer for testing
type MockProducer struct {
	PublishedMessages []kafka.NotificationMessage
	ShouldError       bool
}

func (m *MockProducer) PublishNotification(message kafka.NotificationMessage) error {
	if m.ShouldError {
		return assert.AnError
	}
	m.PublishedMessages = append(m.PublishedMessages, message)
	return nil
}

func (m *MockProducer) Close() error {
	return nil
}

func TestPostNotification_Success(t *testing.T) {
	// Setup
	gin.SetMode(gin.TestMode)
	mockProducer := &MockProducer{}
	handler := NewNotificationHandler(mockProducer)

	router := gin.New()
	router.POST("/notifications", handler.PostNotification)

	// Test data
	payload := map[string]interface{}{
		"channel": "whatsapp",
		"to":      "5521999999999",
		"message": "Test message",
	}
	jsonPayload, _ := json.Marshal(payload)

	// Execute
	req, _ := http.NewRequest("POST", "/notifications", bytes.NewBuffer(jsonPayload))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	// Assert
	assert.Equal(t, http.StatusOK, resp.Code)

	var response map[string]interface{}
	json.Unmarshal(resp.Body.Bytes(), &response)
	assert.Equal(t, "queued", response["status"])
	assert.NotEmpty(t, response["id"])
	assert.Len(t, mockProducer.PublishedMessages, 1)
}

func TestPostNotification_MissingChannel(t *testing.T) {
	// Setup
	gin.SetMode(gin.TestMode)
	mockProducer := &MockProducer{}
	handler := NewNotificationHandler(mockProducer)

	router := gin.New()
	router.POST("/notifications", handler.PostNotification)

	// Test data - missing channel
	payload := map[string]interface{}{
		"to":      "5521999999999",
		"message": "Test message",
	}
	jsonPayload, _ := json.Marshal(payload)

	// Execute
	req, _ := http.NewRequest("POST", "/notifications", bytes.NewBuffer(jsonPayload))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	// Assert
	assert.Equal(t, http.StatusBadRequest, resp.Code)
	assert.Len(t, mockProducer.PublishedMessages, 0)
}

func TestPostNotification_MissingTo(t *testing.T) {
	// Setup
	gin.SetMode(gin.TestMode)
	mockProducer := &MockProducer{}
	handler := NewNotificationHandler(mockProducer)

	router := gin.New()
	router.POST("/notifications", handler.PostNotification)

	// Test data - missing to
	payload := map[string]interface{}{
		"channel": "whatsapp",
		"message": "Test message",
	}
	jsonPayload, _ := json.Marshal(payload)

	// Execute
	req, _ := http.NewRequest("POST", "/notifications", bytes.NewBuffer(jsonPayload))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	// Assert
	assert.Equal(t, http.StatusBadRequest, resp.Code)
	assert.Len(t, mockProducer.PublishedMessages, 0)
}

func TestPostNotification_MissingMessage(t *testing.T) {
	// Setup
	gin.SetMode(gin.TestMode)
	mockProducer := &MockProducer{}
	handler := NewNotificationHandler(mockProducer)

	router := gin.New()
	router.POST("/notifications", handler.PostNotification)

	// Test data - missing message
	payload := map[string]interface{}{
		"channel": "whatsapp",
		"to":      "5521999999999",
	}
	jsonPayload, _ := json.Marshal(payload)

	// Execute
	req, _ := http.NewRequest("POST", "/notifications", bytes.NewBuffer(jsonPayload))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	// Assert
	assert.Equal(t, http.StatusBadRequest, resp.Code)
	assert.Len(t, mockProducer.PublishedMessages, 0)
}

func TestPostNotification_InvalidJSON(t *testing.T) {
	// Setup
	gin.SetMode(gin.TestMode)
	mockProducer := &MockProducer{}
	handler := NewNotificationHandler(mockProducer)

	router := gin.New()
	router.POST("/notifications", handler.PostNotification)

	// Execute with invalid JSON
	req, _ := http.NewRequest("POST", "/notifications", bytes.NewBufferString("invalid json"))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	// Assert
	assert.Equal(t, http.StatusBadRequest, resp.Code)
	assert.Len(t, mockProducer.PublishedMessages, 0)
}

func TestPostNotification_KafkaError(t *testing.T) {
	// Setup
	gin.SetMode(gin.TestMode)
	mockProducer := &MockProducer{ShouldError: true}
	handler := NewNotificationHandler(mockProducer)

	router := gin.New()
	router.POST("/notifications", handler.PostNotification)

	// Test data
	payload := map[string]interface{}{
		"channel": "whatsapp",
		"to":      "5521999999999",
		"message": "Test message",
	}
	jsonPayload, _ := json.Marshal(payload)

	// Execute
	req, _ := http.NewRequest("POST", "/notifications", bytes.NewBuffer(jsonPayload))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	// Assert
	assert.Equal(t, http.StatusInternalServerError, resp.Code)
}

func TestPostNotification_DifferentChannels(t *testing.T) {
	channels := []string{"whatsapp", "email", "sms", "push"}

	for _, channel := range channels {
		t.Run(channel, func(t *testing.T) {
			// Setup
			gin.SetMode(gin.TestMode)
			mockProducer := &MockProducer{}
			handler := NewNotificationHandler(mockProducer)

			router := gin.New()
			router.POST("/notifications", handler.PostNotification)

			// Test data
			payload := map[string]interface{}{
				"channel": channel,
				"to":      "5521999999999",
				"message": "Test message for " + channel,
			}
			jsonPayload, _ := json.Marshal(payload)

			// Execute
			req, _ := http.NewRequest("POST", "/notifications", bytes.NewBuffer(jsonPayload))
			req.Header.Set("Content-Type", "application/json")
			resp := httptest.NewRecorder()
			router.ServeHTTP(resp, req)

			// Assert
			assert.Equal(t, http.StatusOK, resp.Code)
			assert.Len(t, mockProducer.PublishedMessages, 1)
		})
	}
}
