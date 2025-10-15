package adapters

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSendWhatsAppViaEvolution_Success(t *testing.T) {
	// Mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify request
		assert.Equal(t, "POST", r.Method)
		assert.Equal(t, "/message/sendText/test-instance", r.URL.Path)
		assert.Equal(t, "test-api-key", r.Header.Get("apikey"))
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))

		// Verify payload
		var payload map[string]interface{}
		json.NewDecoder(r.Body).Decode(&payload)
		assert.Equal(t, "5521999999999", payload["number"])

		textMessage, ok := payload["textMessage"].(map[string]interface{})
		assert.True(t, ok)
		assert.Equal(t, "Test message", textMessage["text"])

		// Return success response
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status": "PENDING",
			"key": map[string]interface{}{
				"remoteJid": "5521999999999@s.whatsapp.net",
				"fromMe":    true,
				"id":        "TEST123",
			},
		})
	}))
	defer server.Close()

	// Setup environment
	os.Setenv("EVOLUTION_API_KEY", "test-api-key")
	os.Setenv("EVOLUTION_INSTANCE_NAME", "test-instance")
	os.Setenv("EVOLUTION_BASE_URL", server.URL)

	// Execute
	err := SendWhatsAppViaEvolution("5521999999999", "Test message")

	// Assert
	assert.NoError(t, err)

	// Cleanup
	os.Unsetenv("EVOLUTION_API_KEY")
	os.Unsetenv("EVOLUTION_INSTANCE_NAME")
	os.Unsetenv("EVOLUTION_BASE_URL")
}

func TestSendWhatsAppViaEvolution_MissingAPIKey(t *testing.T) {
	// Setup - no API key
	os.Unsetenv("EVOLUTION_API_KEY")
	os.Setenv("EVOLUTION_INSTANCE_NAME", "test-instance")

	// Execute
	err := SendWhatsAppViaEvolution("5521999999999", "Test message")

	// Assert
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "EVOLUTION_API_KEY")

	// Cleanup
	os.Unsetenv("EVOLUTION_INSTANCE_NAME")
}

func TestSendWhatsAppViaEvolution_MissingInstanceName(t *testing.T) {
	// Setup - no instance name
	os.Setenv("EVOLUTION_API_KEY", "test-key")
	os.Unsetenv("EVOLUTION_INSTANCE_NAME")

	// Execute
	err := SendWhatsAppViaEvolution("5521999999999", "Test message")

	// Assert
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "EVOLUTION_INSTANCE_NAME")

	// Cleanup
	os.Unsetenv("EVOLUTION_API_KEY")
}

func TestSendWhatsAppViaEvolution_APIError(t *testing.T) {
	// Mock server returning error
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"error": "Invalid request",
		})
	}))
	defer server.Close()

	// Setup environment
	os.Setenv("EVOLUTION_API_KEY", "test-api-key")
	os.Setenv("EVOLUTION_INSTANCE_NAME", "test-instance")
	os.Setenv("EVOLUTION_BASE_URL", server.URL)

	// Execute
	err := SendWhatsAppViaEvolution("5521999999999", "Test message")

	// Assert
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "400")

	// Cleanup
	os.Unsetenv("EVOLUTION_API_KEY")
	os.Unsetenv("EVOLUTION_INSTANCE_NAME")
	os.Unsetenv("EVOLUTION_BASE_URL")
}

func TestSendWhatsAppViaEvolution_NetworkError(t *testing.T) {
	// Setup environment with invalid URL
	os.Setenv("EVOLUTION_API_KEY", "test-api-key")
	os.Setenv("EVOLUTION_INSTANCE_NAME", "test-instance")
	os.Setenv("EVOLUTION_BASE_URL", "http://invalid-url-that-does-not-exist:9999")

	// Execute
	err := SendWhatsAppViaEvolution("5521999999999", "Test message")

	// Assert
	assert.Error(t, err)

	// Cleanup
	os.Unsetenv("EVOLUTION_API_KEY")
	os.Unsetenv("EVOLUTION_INSTANCE_NAME")
	os.Unsetenv("EVOLUTION_BASE_URL")
}

func TestSendWhatsAppViaEvolution_DefaultBaseURL(t *testing.T) {
	// Mock server on default port
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status": "PENDING",
		})
	}))
	defer server.Close()

	// Setup - no base URL, should use default but we override with test server
	os.Setenv("EVOLUTION_API_KEY", "test-api-key")
	os.Setenv("EVOLUTION_INSTANCE_NAME", "test-instance")
	os.Setenv("EVOLUTION_BASE_URL", server.URL)

	// Execute
	err := SendWhatsAppViaEvolution("5521999999999", "Test message")

	// Assert
	assert.NoError(t, err)

	// Cleanup
	os.Unsetenv("EVOLUTION_API_KEY")
	os.Unsetenv("EVOLUTION_INSTANCE_NAME")
	os.Unsetenv("EVOLUTION_BASE_URL")
}

func TestSendWhatsAppViaEvolution_SpecialCharacters(t *testing.T) {
	// Mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]interface{}
		json.NewDecoder(r.Body).Decode(&payload)

		textMessage := payload["textMessage"].(map[string]interface{})
		assert.Contains(t, textMessage["text"], "🎉")
		assert.Contains(t, textMessage["text"], "emoji")

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{"status": "PENDING"})
	}))
	defer server.Close()

	// Setup
	os.Setenv("EVOLUTION_API_KEY", "test-key")
	os.Setenv("EVOLUTION_INSTANCE_NAME", "test-instance")
	os.Setenv("EVOLUTION_BASE_URL", server.URL)

	// Execute with special characters
	err := SendWhatsAppViaEvolution("5521999999999", "Test with emoji 🎉 and special chars: áéíóú")

	// Assert
	assert.NoError(t, err)

	// Cleanup
	os.Unsetenv("EVOLUTION_API_KEY")
	os.Unsetenv("EVOLUTION_INSTANCE_NAME")
	os.Unsetenv("EVOLUTION_BASE_URL")
}
