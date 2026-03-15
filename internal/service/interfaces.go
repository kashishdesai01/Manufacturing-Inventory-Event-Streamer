package service

import (
	"context"

	"github.com/kashishdesai/manufacturing-inventory-streamer/internal/models"
)

type PartRepository interface {
	GetBySKU(ctx context.Context, sku string) (*models.Part, error)
}

type BOMRepository interface {
	GetByParentSKU(ctx context.Context, parentSKU string) ([]models.BOMItem, error)
}

type InventoryRepository interface {
	GetReadModel(ctx context.Context, sku string) (*models.InventoryReadModel, error)
	ApplyEventAtomic(ctx context.Context, event *models.InventoryEvent) error
}

type Cache interface {
	Get(ctx context.Context, key string, dest interface{}) error
	Set(ctx context.Context, key string, value interface{}) error
	Invalidate(ctx context.Context, key string) error
}

type EventProducer interface {
	PublishEvent(ctx context.Context, partitionKey string, event interface{}) error
}
