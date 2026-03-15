package kafka

import (
	"context"
	"encoding/json"
	"log"
	"strings"
	"time"

	"github.com/kashishdesai/manufacturing-inventory-streamer/internal/models"
	"github.com/kashishdesai/manufacturing-inventory-streamer/internal/service"
	"github.com/segmentio/kafka-go"
)

type Consumer struct {
	reader    *kafka.Reader
	processor *service.EventProcessor
}

func NewConsumer(brokers string, topic string, groupID string, processor *service.EventProcessor) *Consumer {
	brokerList := strings.Split(brokers, ",")
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:  brokerList,
		GroupID:  groupID,
		Topic:    topic,
		MinBytes: 10e3, // 10KB
		MaxBytes: 10e6, // 10MB
	})

	return &Consumer{
		reader:    reader,
		processor: processor,
	}
}

// Start begins a blocking loop reading and processing messages
func (c *Consumer) Start(ctx context.Context) {
	log.Printf("Starting Kafka Consumer on topic: %s", c.reader.Config().Topic)
	for {
		m, err := c.reader.FetchMessage(ctx)
		if err != nil {
			log.Printf("Error fetching message: %v", err)
			if ctx.Err() != nil {
				return // Context canceled
			}
			continue
		}

		var event models.InventoryEvent
		if err := json.Unmarshal(m.Value, &event); err != nil {
			log.Printf("Error unmarshaling event payload: %v | Raw: %s", err, string(m.Value))
			// Skip bad message and commit so we don't block
			c.reader.CommitMessages(ctx, m)
			continue
		}

		event.KafkaOffset = m.Offset

		var err error
		maxRetries := 3
		for i := 0; i < maxRetries; i++ {
			err = c.processor.Process(ctx, event)
			if err == nil {
				break
			}
			log.Printf("Failed to process event %s (attempt %d/%d): %v", event.ID, i+1, maxRetries, err)
			time.Sleep(time.Duration(1<<i) * time.Second) // Exponential backoff: 1s, 2s, 4s
		}

		if err != nil {
			log.Printf("CRITICAL: Exhausted retries for event %s. Dropping message (DLQ not configured)", event.ID)
		}

		// At-least-once delivery: commit offset AFTER successful processing
		if err := c.reader.CommitMessages(ctx, m); err != nil {
			log.Printf("Failed to commit offset: %v", err)
		}
	}
}

func (c *Consumer) Close() error {
	return c.reader.Close()
}
