package layanan

import (
	"context"

	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/model"
	"gorm.io/gorm"
)

type LayananRepo interface {
	Create(ctx context.Context, layanan *model.Layanan) error
	Update(ctx context.Context, layanan *model.Layanan) error
	Delete(ctx context.Context, id string) error
	GetById(ctx context.Context, id string) (*model.Layanan, error)
	GetAll(ctx context.Context) ([]model.Layanan, error)
}

type layananRepository struct {
	db *gorm.DB
}

func NewLayananRepository(db *gorm.DB) LayananRepo {
	return &layananRepository{
		db: db,
	}
}

func (r *layananRepository) Create(ctx context.Context, layanan *model.Layanan) error {
	return r.db.WithContext(ctx).Create(layanan).Error
}

func (r *layananRepository) Update(ctx context.Context, layanan *model.Layanan) error {
	return r.db.WithContext(ctx).Model(&model.Layanan{}).
		Where("id_layanan = ?", layanan.IDLayanan).Updates(layanan).Error
}

func (r *layananRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Where("id_layanan = ?", id).Delete(&model.Layanan{}).Error
}

func (r *layananRepository) GetById(ctx context.Context, id string) (*model.Layanan, error) {
	var layanan model.Layanan
	if err := r.db.WithContext(ctx).Where("id_layanan = ?", id).First(&layanan).Error; err != nil {
		return nil, err
	}
	return &layanan, nil
}

func (r *layananRepository) GetAll(ctx context.Context) ([]model.Layanan, error) {
	var layanan []model.Layanan
	if err := r.db.WithContext(ctx).Find(&layanan).Error; err != nil {
		return nil, err
	}
	return layanan, nil
}
