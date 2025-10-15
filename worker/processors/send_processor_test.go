package processors

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNewSendProcessor(t *testing.T) {
	// Test with Evolution enabled
	os.Setenv("EVOLUTION_ENABLED", "true")
	processor := NewSendProcessor()
	assert.True(t, processor.evolutionEnabled)

	// Test with Evolution disabled
	os.Setenv("EVOLUTION_ENABLED", "false")
	processor = NewSendProcessor()
	assert.False(t, processor.evolutionEnabled)

	// Cleanup
	os.Unsetenv("EVOLUTION_ENABLED")
}

func TestProcessNotification_WhatsAppSimulated(t *testing.T) {
	// Setup - Evolution disabled
	os.Setenv("EVOLUTION_ENABLED", "false")
	processor := NewSendProcessor()

	msg := NotificationMessage{
		ID:        "test-123",
		Channel:   "whatsapp",
		To:        "5521999999999",
		Message:   "Test message",
		Timestamp: time.Now(),
	}

	// Execute
	err := processor.ProcessNotification(msg)

	// Assert
	assert.NoError(t, err)

	// Cleanup
	os.Unsetenv("EVOLUTION_ENABLED")
}

func TestProcessNotification_Email(t *testing.T) {
	processor := NewSendProcessor()

	msg := NotificationMessage{
		ID:        "test-email-123",
		Channel:   "email",
		To:        "test@example.com",
		Message:   "Test email message",
		Timestamp: time.Now(),
	}

	// Execute
	err := processor.ProcessNotification(msg)

	// Assert - email is always simulated
	assert.NoError(t, err)
}

func TestProcessNotification_SMS(t *testing.T) {
	processor := NewSendProcessor()

	msg := NotificationMessage{
		ID:        "test-sms-123",
		Channel:   "sms",
		To:        "5521999999999",
		Message:   "Test SMS message",
		Timestamp: time.Now(),
	}

	// Execute
	err := processor.ProcessNotification(msg)

	// Assert - SMS is always simulated
	assert.NoError(t, err)
}

func TestProcessNotification_GenericChannel(t *testing.T) {
	processor := NewSendProcessor()

	msg := NotificationMessage{
		ID:        "test-generic-123",
		Channel:   "telegram",
		To:        "@testuser",
		Message:   "Test generic message",
		Timestamp: time.Now(),
	}

	// Execute
	err := processor.ProcessNotification(msg)

	// Assert - generic channels are simulated
	assert.NoError(t, err)
}

func TestProcessNotification_MultipleChannels(t *testing.T) {
	channels := []struct {
		channel string
		to      string
	}{
		{"whatsapp", "5521999999999"},
		{"email", "user@example.com"},
		{"sms", "5521888888888"},
		{"push", "device-token-123"},
		{"slack", "#general"},
	}

	os.Setenv("EVOLUTION_ENABLED", "false")
	processor := NewSendProcessor()

	for _, tc := range channels {
		t.Run(tc.channel, func(t *testing.T) {
			msg := NotificationMessage{
				ID:        "test-" + tc.channel,
				Channel:   tc.channel,
				To:        tc.to,
				Message:   "Test message for " + tc.channel,
				Timestamp: time.Now(),
			}

			err := processor.ProcessNotification(msg)
			assert.NoError(t, err)
		})
	}

	os.Unsetenv("EVOLUTION_ENABLED")
}

func TestNotificationMessage_Structure(t *testing.T) {
	now := time.Now()
	msg := NotificationMessage{
		ID:        "test-123",
		Channel:   "whatsapp",
		To:        "5521999999999",
		Message:   "Hello World",
		Timestamp: now,
	}

	assert.Equal(t, "test-123", msg.ID)
	assert.Equal(t, "whatsapp", msg.Channel)
	assert.Equal(t, "5521999999999", msg.To)
	assert.Equal(t, "Hello World", msg.Message)
	assert.Equal(t, now, msg.Timestamp)
}
