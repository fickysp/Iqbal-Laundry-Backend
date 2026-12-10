package layanan

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/model"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/pkg/sentinel"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type LayananRepository interface {
	Create(ctx context.Context, layanan *model.Layanan) error
	FindAll(ctx context.Context) ([]model.Layanan, error)
	FindByID(ctx context.Context, id uuid.UUID) (*model.Layanan, error)
	FindByJenisLayanan(ctx context.Context, jenis string) (*model.Layanan, error)
	Update(ctx context.Context, id uuid.UUID, layanan UpdateLayananRequest) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type layananRepository struct {
	db *gorm.DB
}

func NewLayananRepository(db *gorm.DB) LayananRepository {
	return &layananRepository{db: db}
}

func (r *layananRepository) Create(ctx context.Context, layanan *model.Layanan) error {
	return r.db.WithContext(ctx).Create(layanan).Error
}

func (r *layananRepository) FindAll(ctx context.Context) ([]model.Layanan, error) {
	list := make([]model.Layanan, 0)
	if err := r.db.WithContext(ctx).Order("jenis_layanan ASC").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *layananRepository) FindByID(ctx context.Context, id uuid.UUID) (*model.Layanan, error) {
	var layanan model.Layanan
	err := r.db.WithContext(ctx).Where("id_layanan = ?", id).First(&layanan).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) || errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &layanan, nil
}

func (r *layananRepository) FindByJenisLayanan(ctx context.Context, jenis string) (*model.Layanan, error) {
	var layanan model.Layanan
	err := r.db.WithContext(ctx).
		Where("LOWER(jenis_layanan) = ?", strings.ToLower(strings.TrimSpace(jenis))).
		First(&layanan).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) || errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &layanan, nil
}

func (r *layananRepository) Update(ctx context.Context, id uuid.UUID, layanan UpdateLayananRequest) error {
	result := r.db.WithContext(ctx).
		Model(&model.Layanan{}).
		Where("id_layanan = ?", id).
		Updates(layanan)

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return sentinel.ErrLayananNotFound
	}
	return nil
}

func (r *layananRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).
		Where("id_layanan = ?", id).
		Delete(&model.Layanan{})

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return sentinel.ErrLayananNotFound
	}
	return nil
}
