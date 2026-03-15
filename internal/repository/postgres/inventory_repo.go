package postgres

import (
	"context"

	"github.com/kashishdesai/manufacturing-inventory-streamer/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type InventoryRepository struct {
	db *gorm.DB
}

func NewInventoryRepository(db *gorm.DB) *InventoryRepository {
	return &InventoryRepository{db: db}
}

// AppendEvent stores the raw event in the write model
func (r *InventoryRepository) AppendEvent(ctx context.Context, event *models.InventoryEvent) error {
	return r.db.WithContext(ctx).Create(event).Error
}

// ApplyEventAtomic handles the full CQRS write side logic in a single transaction with row-level locks
func (r *InventoryRepository) ApplyEventAtomic(ctx context.Context, event *models.InventoryEvent) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. Store the raw event
		if err := tx.Create(event).Error; err != nil {
			return err
		}

		// 2. Lock the read model row for update (or create if not exists)
		var model models.InventoryReadModel
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("sku = ?", event.SKU).First(&model).Error
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				model = models.InventoryReadModel{SKU: event.SKU}
				if createErr := tx.Create(&model).Error; createErr != nil {
					return createErr
				}
			} else {
				return err
			}
		}

		// 3. Apply the business logic securely under the lock
		switch event.EventType {
		case models.EventPartReceived:
			model.QuantityOnHand += event.QuantityDelta
		case models.EventPartConsumed:
			model.QuantityOnHand -= event.QuantityDelta
		case models.EventPartAdjusted:
			model.QuantityOnHand += event.QuantityDelta
		}

		model.TotalValue = model.QuantityOnHand * event.UnitCostSnapshot
		// Using the string ID field. The struct has ID which is a uuid.
		model.LastEventID = event.ID

		// 4. Save the result
		return tx.Save(&model).Error
	})
}

// GetReadModel retrieves the current materialized state
func (r *InventoryRepository) GetReadModel(ctx context.Context, sku string) (*models.InventoryReadModel, error) {
	var model models.InventoryReadModel
	err := r.db.WithContext(ctx).Where("sku = ?", sku).First(&model).Error
	if err != nil {
		return nil, err
	}
	return &model, nil
}
