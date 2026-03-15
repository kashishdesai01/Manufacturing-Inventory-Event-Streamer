package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/kashishdesai/manufacturing-inventory-streamer/internal/models"
)

type InventoryService struct {
	partRepo PartRepository
	producer EventProducer
}

func NewInventoryService(partRepo PartRepository, producer EventProducer) *InventoryService {
	return &InventoryService{
		partRepo: partRepo,
		producer: producer,
	}
}

// RecordInventoryChange handles the write path: verifies the SKU exists, and publishes an event.
func (s *InventoryService) RecordInventoryChange(ctx context.Context, eventType string, sku string, quantityDelta float64, refDoc string) (*models.InventoryEvent, error) {
	// 1. Verify part exists to get its current unit cost
	part, err := s.partRepo.GetBySKU(ctx, sku)
	if err != nil {
		return nil, errors.New("part not found: " + sku)
	}

	// 2. Construct the event
	event := &models.InventoryEvent{
		ID:               uuid.New(),
		EventType:        eventType,
		SKU:              sku,
		QuantityDelta:    quantityDelta,
		UnitCostSnapshot: part.UnitCost,
		ReferenceDoc:     refDoc,
		OccurredAt:       time.Now().UTC(),
	}

	// 3. Publish to Kafka (this is the single source of truth for mutations)
	err = s.producer.PublishEvent(ctx, part.SKU, event)
	if err != nil {
		return nil, err
	}

	return event, nil
}
