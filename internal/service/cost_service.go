package service

import (
	"context"
	"fmt"
	"log"

	"github.com/kashishdesai/manufacturing-inventory-streamer/internal/models"
)

type CostService struct {
	partRepo      PartRepository
	bomRepo       BOMRepository
	inventoryRepo InventoryRepository
	cache         Cache
}

func NewCostService(pr PartRepository, br BOMRepository, ir InventoryRepository, cache Cache) *CostService {
	return &CostService{
		partRepo:      pr,
		bomRepo:       br,
		inventoryRepo: ir,
		cache:         cache,
	}
}

type CostMetrics struct {
	SKU            string  `json:"sku"`
	QuantityOnHand float64 `json:"quantity_on_hand"`
	UnitCost       float64 `json:"unit_cost"`
	TotalValue     float64 `json:"total_value"`
}

// GetSKUCost retrieves cost metrics, preferring Redis cache, falling back to PostgreSQL
func (s *CostService) GetSKUCost(ctx context.Context, sku string) (*CostMetrics, error) {
	cacheKey := fmt.Sprintf("cost:sku:%s", sku)
	
	// 1. Try Redis
	var cached CostMetrics
	err := s.cache.Get(ctx, cacheKey, &cached)
	if err == nil {
		log.Printf("Cache HIT for %s", sku)
		return &cached, nil
	}

	log.Printf("Cache MISS for %s", sku)

	// 2. Fallback to reading from PostgreSQL models
	part, err := s.partRepo.GetBySKU(ctx, sku)
	if err != nil {
		return nil, err
	}

	readModel, err := s.inventoryRepo.GetReadModel(ctx, sku)
	if err != nil {
		// If read model doesn't exist yet, return 0 quantities
		readModel = &models.InventoryReadModel{
			SKU:            sku,
			QuantityOnHand: 0,
			TotalValue:     0,
		}
	}

	metrics := &CostMetrics{
		SKU:            part.SKU,
		QuantityOnHand: readModel.QuantityOnHand,
		UnitCost:       part.UnitCost,
		TotalValue:     readModel.TotalValue,
	}

	// 3. Write back to Redis
	_ = s.cache.Set(ctx, cacheKey, metrics)

	return metrics, nil
}

// CalculateBOMCost performs a recursive or linear rollup of a BOM's material costs
func (s *CostService) CalculateBOMCost(ctx context.Context, parentSKU string) (float64, error) {
	// Get all components for this parent
	items, err := s.bomRepo.GetByParentSKU(ctx, parentSKU)
	if err != nil {
		return 0, err
	}

	if len(items) == 0 {
		return 0, fmt.Errorf("no BOM found for %s", parentSKU)
	}

	totalCost := 0.0

	for _, item := range items {
		// Note: We use GetSKUCost so it leverages the hot Redis cache for each component
		metrics, err := s.GetSKUCost(ctx, item.ComponentSKU)
		if err != nil {
			log.Printf("Warning: failed to get cost for component %s: %v", item.ComponentSKU, err)
			continue
		}
		totalCost += metrics.UnitCost * item.Quantity
	}

	return totalCost, nil
}
