package processors

import (
	"fmt"
	"os"
	"time"

	"notification-demo/api/adapters"
)

// NotificationMessage represents a notification message
type NotificationMessage struct {
	ID        string    `json:"id"`
	Channel   string    `json:"channel"`
	To        string    `json:"to"`
	Message   string    `json:"message"`
	Timestamp time.Time `json:"timestamp"`
}

// SendProcessor handles the processing and sending of notifications
type SendProcessor struct {
	evolutionEnabled bool
}

// NewSendProcessor creates a new send processor instance
func NewSendProcessor() *SendProcessor {
	evolutionEnabled := os.Getenv("EVOLUTION_ENABLED") == "true"

	return &SendProcessor{
		evolutionEnabled: evolutionEnabled,
	}
}

// ProcessNotification processes a notification message and sends it via appropriate channel
func (p *SendProcessor) ProcessNotification(msg NotificationMessage) error {
	fmt.Printf("[Worker] Processing notification - ID: %s, Channel: %s, To: %s\n",
		msg.ID, msg.Channel, msg.To)

	switch msg.Channel {
	case "whatsapp":
		return p.processWhatsApp(msg)
	case "email":
		return p.processEmail(msg)
	case "sms":
		return p.processSMS(msg)
	default:
		return p.processGeneric(msg)
	}
}

// processWhatsApp handles WhatsApp message sending via Evolution API
func (p *SendProcessor) processWhatsApp(msg NotificationMessage) error {
	fmt.Printf("[Worker] Enviando notificação via WhatsApp para %s: %s\n", msg.To, msg.Message)

	if p.evolutionEnabled {
		err := adapters.SendWhatsAppViaEvolution(msg.To, msg.Message)
		if err != nil {
			fmt.Printf("[Worker] Erro ao enviar via Evolution API: %v\n", err)
			return fmt.Errorf("failed to send WhatsApp via Evolution API: %w", err)
		}
		fmt.Printf("[Worker] Mensagem WhatsApp enviada com sucesso via Evolution API\n")
		return nil
	}

	// Evolution API desabilitado - simula envio
	fmt.Printf("[Worker] Evolution API desabilitado - simulando envio\n")
	fmt.Printf("[Worker] [SIMULATED] WhatsApp message sent to %s: %s\n", msg.To, msg.Message)
	return nil
}

// processEmail handles email message sending (simulation only)
func (p *SendProcessor) processEmail(msg NotificationMessage) error {
	fmt.Printf("[Worker] Enviando notificação via email para %s: %s\n", msg.To, msg.Message)

	// TODO: In production, integrate with email service (SendGrid, AWS SES, etc.)
	fmt.Printf("[Worker] [SIMULATED] Email sent to %s: %s\n", msg.To, msg.Message)

	// Simulate some processing time
	time.Sleep(100 * time.Millisecond)

	return nil
}

// processSMS handles SMS message sending (simulation only)
func (p *SendProcessor) processSMS(msg NotificationMessage) error {
	fmt.Printf("[Worker] Enviando notificação via sms para %s: %s\n", msg.To, msg.Message)

	// TODO: In production, integrate with SMS service (Twilio, AWS SNS, etc.)
	fmt.Printf("[Worker] [SIMULATED] SMS sent to %s: %s\n", msg.To, msg.Message)

	// Simulate some processing time
	time.Sleep(150 * time.Millisecond)

	return nil
}

// processGeneric handles unknown channels (simulation only)
func (p *SendProcessor) processGeneric(msg NotificationMessage) error {
	fmt.Printf("[Worker] Enviando notificação via %s para %s: %s\n", msg.Channel, msg.To, msg.Message)

	// TODO: In production, log warning about unknown channel or implement plugin system
	fmt.Printf("[Worker] [SIMULATED] Notification sent via %s to %s: %s\n",
		msg.Channel, msg.To, msg.Message)

	return nil
}
