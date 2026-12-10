package voucher

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/model"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/pkg/sentinel"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type VoucherRepository interface {
	Create(ctx context.Context, voucher *model.Voucher) error
	FindAll(ctx context.Context) ([]model.Voucher, error)
	FindActive(ctx context.Context, now time.Time) ([]model.Voucher, error)
	FindByID(ctx context.Context, id uuid.UUID) (*model.Voucher, error)
	FindByKode(ctx context.Context, kode string) (*model.Voucher, error)
	FindUnexpiredByKode(ctx context.Context, kode string, now time.Time, excludeID *uuid.UUID) (*model.Voucher, error)
	Update(ctx context.Context, id uuid.UUID, voucher UpdateVoucherRequest) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type voucherRepository struct {
	db *gorm.DB
}

func NewVoucherRepository(db *gorm.DB) VoucherRepository {
	return &voucherRepository{db: db}
}

func (r *voucherRepository) Create(ctx context.Context, voucher *model.Voucher) error {
	return r.db.WithContext(ctx).Create(voucher).Error
}

func (r *voucherRepository) FindAll(ctx context.Context) ([]model.Voucher, error) {
	list := make([]model.Voucher, 0)
	if err := r.db.WithContext(ctx).Order("tanggal_akhir DESC").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *voucherRepository) FindActive(ctx context.Context, now time.Time) ([]model.Voucher, error) {
	list := make([]model.Voucher, 0)
	err := r.db.WithContext(ctx).
		Where("tanggal_mulai <= ? AND tanggal_akhir >= ?", now, now).
		Order("tanggal_akhir ASC").
		Find(&list).Error
	if err != nil {
		return nil, err
	}
	return list, nil
}

func (r *voucherRepository) FindByID(ctx context.Context, id uuid.UUID) (*model.Voucher, error) {
	var voucher model.Voucher
	err := r.db.WithContext(ctx).Where("id_voucher = ?", id).First(&voucher).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) || errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &voucher, nil
}

func (r *voucherRepository) FindByKode(ctx context.Context, kode string) (*model.Voucher, error) {
	var voucher model.Voucher
	err := r.db.WithContext(ctx).Where("UPPER(kode) = UPPER(?)", kode).First(&voucher).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) || errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &voucher, nil
}

func (r *voucherRepository) FindUnexpiredByKode(ctx context.Context, kode string, now time.Time, excludeID *uuid.UUID) (*model.Voucher, error) {
	var voucher model.Voucher
	query := r.db.WithContext(ctx).Where("kode = ? AND tanggal_akhir >= ?", kode, now)
	if excludeID != nil {
		query = query.Where("id_voucher != ?", *excludeID)
	}

	err := query.First(&voucher).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) || errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &voucher, nil
}

func (r *voucherRepository) Update(ctx context.Context, id uuid.UUID, voucher UpdateVoucherRequest) error {
	result := r.db.WithContext(ctx).
		Model(&model.Voucher{}).
		Where("id_voucher = ?", id).
		Updates(voucher)

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return sentinel.ErrVoucherNotFound
	}
	return nil
}

func (r *voucherRepository) Delete(ctx context.Context, id uuid.UUID) error {
	result := r.db.WithContext(ctx).
		Where("id_voucher = ?", id).
		Delete(&model.Voucher{})

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return sentinel.ErrVoucherNotFound
	}
	return nil
}
