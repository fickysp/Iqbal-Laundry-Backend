package pengeluaran

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/model"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/pkg/sentinel"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type PengeluaranRepository interface {
	Create(ctx context.Context, pengeluaran *model.Pengeluaran) error
	FindAll(ctx context.Context, kategori model.KategoriPengeluaran, startDate, endDate *time.Time, page, limit int) ([]model.Pengeluaran, int64, error)
	FindByID(ctx context.Context, id uuid.UUID) (*model.Pengeluaran, error)
	Update(ctx context.Context, id uuid.UUID, req UpdatePengeluaranRequest) error
	Delete(ctx context.Context, id uuid.UUID) error
	SumNominalByKategoriAndRange(ctx context.Context, kategoris []model.KategoriPengeluaran, startDate, endDate time.Time) (decimal.Decimal, error)
}

type pengeluaranRepository struct {
	db *gorm.DB
}

func NewPengeluaranRepository(db *gorm.DB) PengeluaranRepository {
	return &pengeluaranRepository{db: db}
}

func (r *pengeluaranRepository) Create(ctx context.Context, pengeluaran *model.Pengeluaran) error {
	return r.db.WithContext(ctx).Create(pengeluaran).Error
}

func (r *pengeluaranRepository) FindAll(ctx context.Context, kategori model.KategoriPengeluaran, startDate, endDate *time.Time, page, limit int) ([]model.Pengeluaran, int64, error) {
	query := r.db.WithContext(ctx).Model(&model.Pengeluaran{})

	if kategori != "" {
		query = query.Where("kategori = ?", kategori)
	}
	if startDate != nil {
		query = query.Where("tanggal >= ?", *startDate)
	}
	if endDate != nil {
		query = query.Where("tanggal <= ?", *endDate)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	list := make([]model.Pengeluaran, 0)
	offset := (page - 1) * limit
	if err := query.Order("tanggal DESC").Limit(limit).Offset(offset).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *pengeluaranRepository) FindByID(ctx context.Context, id uuid.UUID) (*model.Pengeluaran, error) {
	var pengeluaran model.Pengeluaran
	err := r.db.WithContext(ctx).Where("id_pengeluaran = ?", id).First(&pengeluaran).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) || errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &pengeluaran, nil
}

func (r *pengeluaranRepository) Update(ctx context.Context, id uuid.UUID, req UpdatePengeluaranRequest) error {
	result := r.db.WithContext(ctx).
		Model(&model.Pengeluaran{}).
		Where("id_pengeluaran = ?", id).
		Updates(req)

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return sentinel.ErrPengeluaranNotFound
	}
	return nil
}

func (r *pengeluaranRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).
		Where("id_pengeluaran = ?", id).
		Delete(&model.Pengeluaran{})

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return sentinel.ErrPengeluaranNotFound
	}
	return nil
}

func (r *pengeluaranRepository) SumNominalByKategoriAndRange(
	ctx context.Context,
	kategoris []model.KategoriPengeluaran,
	startDate, endDate time.Time,
) (decimal.Decimal, error) {
	var totalStr sql.NullString
	err := r.db.WithContext(ctx).
		Model(&model.Pengeluaran{}).
		Select("COALESCE(SUM(nominal), 0)").
		Where("kategori IN ? AND tanggal >= ? AND tanggal < ?", kategoris, startDate, endDate).
		Scan(&totalStr).Error

	if err != nil {
		return decimal.Zero, err
	}
	if !totalStr.Valid || totalStr.String == "" {
		return decimal.Zero, nil
	}

	total, err := decimal.NewFromString(totalStr.String)
	if err != nil {
		return decimal.Zero, err
	}
	return total, nil
}
