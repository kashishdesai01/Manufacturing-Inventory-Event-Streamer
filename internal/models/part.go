package models

import (
	"time"

	"github.com/google/uuid"
)

type Part struct {
	ID            uuid.UUID `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	SKU           string    `json:"sku" gorm:"uniqueIndex;not null"`
	Name          string    `json:"name" gorm:"not null"`
	UnitCost      float64   `json:"unit_cost" gorm:"type:decimal(12,4);not null"`
	UnitOfMeasure string    `json:"unit_of_measure" gorm:"not null"` // e.g., 'each', 'kg', 'meter'
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}
