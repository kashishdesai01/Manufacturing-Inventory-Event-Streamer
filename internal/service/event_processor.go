package service

import (
	"context"
	"fmt"
	"log"

	"github.com/kashishdesai/manufacturing-inventory-streamer/internal/models"
)

type EventProcessor struct {
	invRepo InventoryRepository
	cache   Cache
}

func NewEventProcessor(invRepo InventoryRepository, cache Cache) *EventProcessor {
	return &EventProcessor{
		invRepo: invRepo,
		cache:   cache,
	}
}

// Process handles a single incoming Kafka event.
func (p *EventProcessor) Process(ctx context.Context, event models.InventoryEvent) error {
	// 1. Apply the event to the DB atomically (CQRS read model + event store)
	err := p.invRepo.ApplyEventAtomic(ctx, &event)
	if err != nil {
		return fmt.Errorf("failed to apply event atomically for %s: %w", event.SKU, err)
	}

	// 2. Invalidate Redis Cache for this SKU so next read fetches fresh data
	cacheKey := fmt.Sprintf("cost:sku:%s", event.SKU)
	_ = p.cache.Invalidate(ctx, cacheKey)

	log.Printf("Successfully processed event %s for SKU %s", event.ID, event.SKU)
	return nil
}
