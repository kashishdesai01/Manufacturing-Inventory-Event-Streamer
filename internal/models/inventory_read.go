package models

import (
	"time"

	"github.com/google/uuid"
)

// InventoryReadModel represents the materialized aggregated state for a given SKU.
// This is the CQRS read model, updated by the Kafka consumer.
type InventoryReadModel struct {
	SKU            string    `json:"sku" gorm:"primaryKey;not null"`
	QuantityOnHand float64   `json:"quantity_on_hand" gorm:"type:decimal(10,4);default:0.0"`
	TotalValue     float64   `json:"total_value" gorm:"type:decimal(12,4);default:0.0"`
	LastEventID    uuid.UUID `json:"last_event_id" gorm:"type:uuid"`
	UpdatedAt      time.Time `json:"updated_at"`
}
