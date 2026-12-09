package transaksi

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

type TransaksiRepository interface {
	FindByID(ctx context.Context, id uuid.UUID) (*model.Transaksi, error)
	FindByPesananID(ctx context.Context, idPesanan uuid.UUID) (*model.Transaksi, error)
	UpdateStatus(ctx context.Context, idTransaksi uuid.UUID, status model.StatusPembayaran, waktuBayar *time.Time, metode *string) error
	UpdateStatusWebhookTx(ctx context.Context, idPesanan uuid.UUID, statusBayar model.StatusPembayaran, waktuBayar *time.Time) error
}

type transaksiRepository struct {
	db *gorm.DB
}

func NewTransaksiRepository(db *gorm.DB) TransaksiRepository {
	return &transaksiRepository{db: db}
}

func (r *transaksiRepository) FindByID(ctx context.Context, id uuid.UUID) (*model.Transaksi, error) {
	var trx model.Transaksi
	err := r.db.WithContext(ctx).Where("id_transaksi = ?", id).First(&trx).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) || errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &trx, nil
}

func (r *transaksiRepository) FindByPesananID(ctx context.Context, idPesanan uuid.UUID) (*model.Transaksi, error) {
	var trx model.Transaksi
	err := r.db.WithContext(ctx).Where("id_pesanan = ?", idPesanan).Order("created_at DESC").First(&trx).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) || errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &trx, nil
}

func (r *transaksiRepository) UpdateStatus(
	ctx context.Context,
	idTransaksi uuid.UUID,
	status model.StatusPembayaran,
	waktuBayar *time.Time,
	metode *string,
) error {
	updates := map[string]any{
		"status_pembayaran": status,
	}
	if waktuBayar != nil {
		updates["waktu_bayar"] = *waktuBayar
	}
	if metode != nil {
		updates["metode_pembayaran"] = *metode
	}

	result := r.db.WithContext(ctx).Model(&model.Transaksi{}).Where("id_transaksi = ?", idTransaksi).Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return sentinel.ErrPesananNotFound
	}
	return nil
}

func (r *transaksiRepository) UpdateStatusWebhookTx(
	ctx context.Context,
	idPesanan uuid.UUID,
	statusBayar model.StatusPembayaran,
	waktuBayar *time.Time,
) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		trxUpdates := map[string]any{
			"status_pembayaran": statusBayar,
		}
		if waktuBayar != nil {
			trxUpdates["waktu_bayar"] = *waktuBayar
		}
		if err := tx.Model(&model.Transaksi{}).Where("id_pesanan = ?", idPesanan).Updates(trxUpdates).Error; err != nil {
			return err
		}

		return nil
	})
}
