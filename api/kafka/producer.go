package kafka

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/Shopify/sarama"
)

// NotificationMessage represents a notification to be processed
type NotificationMessage struct {
	ID        string    `json:"id"`
	Channel   string    `json:"channel"`
	To        string    `json:"to"`
	Message   string    `json:"message"`
	Timestamp time.Time `json:"timestamp"`
}

// Producer wraps Kafka producer functionality
type Producer struct {
	producer sarama.SyncProducer
}

// InitKafkaProducer creates and returns a new Kafka producer
func InitKafkaProducer(brokerAddr string) (*Producer, error) {
	config := sarama.NewConfig()
	config.Producer.RequiredAcks = sarama.WaitForAll // Wait for all in-sync replicas to ack
	config.Producer.Retry.Max = 5                    // Retry up to 5 times to produce the message
	config.Producer.Return.Successes = true

	producer, err := sarama.NewSyncProducer([]string{brokerAddr}, config)
	if err != nil {
		return nil, fmt.Errorf("failed to create Kafka producer: %w", err)
	}

	fmt.Printf("[API] Kafka producer initialized, broker: %s\n", brokerAddr)
	return &Producer{producer: producer}, nil
}

// PublishNotification sends a notification message to Kafka
func (p *Producer) PublishNotification(msg NotificationMessage) error {
	// Serialize message to JSON
	msgBytes, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("failed to marshal notification message: %w", err)
	}

	// Create Kafka message
	kafkaMsg := &sarama.ProducerMessage{
		Topic: "notifications",
		Key:   sarama.StringEncoder(msg.ID),
		Value: sarama.ByteEncoder(msgBytes),
	}

	// Send message
	partition, offset, err := p.producer.SendMessage(kafkaMsg)
	if err != nil {
		return fmt.Errorf("failed to send message to Kafka: %w", err)
	}

	fmt.Printf("[API] Message published to partition %d at offset %d\n", partition, offset)
	return nil
}

// Close gracefully shuts down the producer
func (p *Producer) Close() error {
	if p.producer != nil {
		return p.producer.Close()
	}
	return nil
}
