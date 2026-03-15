package postgres

import (
	"context"

	"github.com/kashishdesai/manufacturing-inventory-streamer/internal/models"
	"gorm.io/gorm"
)

type PartRepository struct {
	db *gorm.DB
}

func NewPartRepository(db *gorm.DB) *PartRepository {
	return &PartRepository{db: db}
}

func (r *PartRepository) Create(ctx context.Context, part *models.Part) error {
	return r.db.WithContext(ctx).Create(part).Error
}

func (r *PartRepository) GetBySKU(ctx context.Context, sku string) (*models.Part, error) {
	var part models.Part
	err := r.db.WithContext(ctx).Where("sku = ?", sku).First(&part).Error
	if err != nil {
		return nil, err
	}
	return &part, nil
}

func (r *PartRepository) Update(ctx context.Context, part *models.Part) error {
	return r.db.WithContext(ctx).Save(part).Error
}
