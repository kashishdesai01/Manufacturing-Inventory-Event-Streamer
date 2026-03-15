package postgres

import (
	"context"

	"github.com/kashishdesai/manufacturing-inventory-streamer/internal/models"
	"gorm.io/gorm"
)

type BOMRepository struct {
	db *gorm.DB
}

func NewBOMRepository(db *gorm.DB) *BOMRepository {
	return &BOMRepository{db: db}
}

func (r *BOMRepository) CreateItem(ctx context.Context, item *models.BOMItem) error {
	return r.db.WithContext(ctx).Create(item).Error
}

func (r *BOMRepository) GetByParentSKU(ctx context.Context, parentSKU string) ([]models.BOMItem, error) {
	var items []models.BOMItem
	err := r.db.WithContext(ctx).Where("parent_sku = ?", parentSKU).Find(&items).Error
	if err != nil {
		return nil, err
	}
	return items, nil
}
