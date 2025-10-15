package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"notification-demo/worker/processors"

	"github.com/Shopify/sarama"
)

// Consumer wraps Kafka consumer functionality
type Consumer struct {
	consumerGroup sarama.ConsumerGroup
	processor     *processors.SendProcessor
}

// ConsumerGroupHandler implements sarama.ConsumerGroupHandler interface
type ConsumerGroupHandler struct {
	processor *processors.SendProcessor
}

// InitKafkaConsumer creates and returns a new Kafka consumer
func InitKafkaConsumer(brokerAddr, groupID string, processor *processors.SendProcessor) (*Consumer, error) {
	config := sarama.NewConfig()
	config.Consumer.Group.Rebalance.Strategy = sarama.BalanceStrategyRoundRobin
	config.Consumer.Offsets.Initial = sarama.OffsetNewest

	consumerGroup, err := sarama.NewConsumerGroup([]string{brokerAddr}, groupID, config)
	if err != nil {
		return nil, fmt.Errorf("failed to create Kafka consumer group: %w", err)
	}

	fmt.Printf("[Worker] Kafka consumer initialized, broker: %s, group: %s\n", brokerAddr, groupID)
	return &Consumer{
		consumerGroup: consumerGroup,
		processor:     processor,
	}, nil
}

// Start begins consuming messages from Kafka
func (c *Consumer) Start(ctx context.Context) error {
	handler := &ConsumerGroupHandler{processor: c.processor}
	topics := []string{"notifications"}

	fmt.Printf("[Worker] Starting to consume from topics: %v\n", topics)

	for {
		// Consumer should be in a loop, as consumer.Consume() is blocking
		if err := c.consumerGroup.Consume(ctx, topics, handler); err != nil {
			return fmt.Errorf("error consuming messages: %w", err)
		}

		// Check if context was cancelled
		if ctx.Err() != nil {
			return ctx.Err()
		}
	}
}

// Close gracefully shuts down the consumer
func (c *Consumer) Close() error {
	if c.consumerGroup != nil {
		return c.consumerGroup.Close()
	}
	return nil
}

// Setup is run at the beginning of a new session, before ConsumeClaim
func (h *ConsumerGroupHandler) Setup(sarama.ConsumerGroupSession) error {
	fmt.Println("[Worker] Consumer group session setup")
	return nil
}

// Cleanup is run at the end of a session, once all ConsumeClaim goroutines have exited
func (h *ConsumerGroupHandler) Cleanup(sarama.ConsumerGroupSession) error {
	fmt.Println("[Worker] Consumer group session cleanup")
	return nil
}

// ConsumeClaim must start a consumer loop of ConsumerGroupClaim's Messages()
func (h *ConsumerGroupHandler) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	// NOTE: The `ConsumeClaim` itself is called inside a goroutine
	for {
		select {
		case message := <-claim.Messages():
			if message == nil {
				return nil
			}

			fmt.Printf("[Worker] Message received: partition=%d offset=%d\n", message.Partition, message.Offset)

			// Parse message
			var notification processors.NotificationMessage
			if err := json.Unmarshal(message.Value, &notification); err != nil {
				log.Printf("[Worker] Error parsing message: %v\n", err)
				// Mark message as processed even if parsing failed to avoid infinite retry
				session.MarkMessage(message, "")
				continue
			}

			// Process notification
			if err := h.processor.ProcessNotification(notification); err != nil {
				log.Printf("[Worker] Error processing notification %s: %v\n", notification.ID, err)
				// TODO: In production, implement dead letter queue (DLQ) for failed messages
				// For now, we'll mark as processed to avoid infinite retry
			} else {
				fmt.Printf("[Worker] Successfully processed notification %s\n", notification.ID)
			}

			// Mark message as processed
			session.MarkMessage(message, "")

		case <-session.Context().Done():
			return nil
		}
	}
}
