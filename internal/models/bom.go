package models

import (
	"github.com/google/uuid"
)

// BOMItem represents a component required to build a parent part/finished good.
type BOMItem struct {
	ID           uuid.UUID `json:"id" gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ParentSKU    string    `json:"parent_sku" gorm:"index;not null"`
	ComponentSKU string    `json:"component_sku" gorm:"index;not null"`
	Quantity     float64   `json:"quantity" gorm:"type:decimal(10,4);not null"`
}
