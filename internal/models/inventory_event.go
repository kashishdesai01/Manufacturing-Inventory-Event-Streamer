package models

import (
	"time"

	"github.com/google/uuid"
)

const (
	EventPartReceived = "part_received"
	EventPartConsumed = "part_consumed"
	EventPartAdjusted = "part_adjusted"
)

// InventoryEvent represents an immutable fact about an inventory change.
// It is the message payload published to Kafka and also stored in the write model.
type InventoryEvent struct {
	ID               uuid.UUID `json:"event_id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	EventType        string    `json:"event_type" gorm:"not null"`
	SKU              string    `json:"sku" gorm:"index;not null"`
	QuantityDelta    float64   `json:"quantity_delta" gorm:"type:decimal(10,4);not null"`
	UnitCostSnapshot float64   `json:"unit_cost_snapshot" gorm:"type:decimal(12,4);not null"`
	ReferenceDoc     string    `json:"reference_doc"`
	OccurredAt       time.Time `json:"occurred_at" gorm:"not null"`
	KafkaOffset      int64     `json:"kafka_offset" gorm:"index"` // Used for idempotency
}
