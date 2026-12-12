package pesanan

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

type PesananRepository interface {
	CreatePesananTx(ctx context.Context, pesanan *model.Pesanan, pelanggan *model.Pelanggan, transaksi *model.Transaksi) error
	FindByID(ctx context.Context, id uuid.UUID) (*model.Pesanan, *model.Transaksi, error)
	FindByUser(ctx context.Context, userID uuid.UUID, status *model.StatusPesanan, page, limit int) ([]model.Pesanan, int64, error)
	FindAll(ctx context.Context, status *model.StatusPesanan, page, limit int) ([]model.Pesanan, int64, error)
	FindLacak(ctx context.Context, idPesanan uuid.UUID) (*model.Pesanan, *model.Transaksi, error)
	UpdateStatusAdmin(ctx context.Context, idPesanan uuid.UUID, status model.StatusPesanan, idKurirJemput, idKurirAntar *uuid.UUID) error
	UpdateTransaksiSnap(ctx context.Context, idTransaksi uuid.UUID, midtransOrderID, snapToken, snapURL string) error
	FindPelangganByUserID(ctx context.Context, userID uuid.UUID) (*model.Pelanggan, error)
	FindLayananByID(ctx context.Context, id uuid.UUID) (*model.Layanan, error)
	FindVoucherByID(ctx context.Context, id uuid.UUID) (*model.Voucher, error)
}

type pesananRepository struct {
	db *gorm.DB
}

func NewPesananRepository(db *gorm.DB) PesananRepository {
	return &pesananRepository{db: db}
}

func (r *pesananRepository) CreatePesananTx(
	ctx context.Context,
	pesanan *model.Pesanan,
	pelanggan *model.Pelanggan,
	transaksi *model.Transaksi,
) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Jika pelanggan tamu baru belum tersimpan di DB
		if pelanggan != nil && pelanggan.IDPelanggan != uuid.Nil {
			var existing model.Pelanggan
			err := tx.Where("id_pelanggan = ?", pelanggan.IDPelanggan).First(&existing).Error
			if err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) || errors.Is(err, sql.ErrNoRows) {
					if err := tx.Create(pelanggan).Error; err != nil {
						return err
					}
				} else {
					return err
				}
			}
		}

		if err := tx.Create(pesanan).Error; err != nil {
			return err
		}

		if transaksi != nil {
			transaksi.IDPesanan = pesanan.IDPesanan
			if err := tx.Create(transaksi).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

func (r *pesananRepository) FindByID(ctx context.Context, id uuid.UUID) (*model.Pesanan, *model.Transaksi, error) {
	var pesanan model.Pesanan
	err := r.db.WithContext(ctx).
		Preload("Pelanggan").
		Preload("Pelanggan.User").
		Preload("Layanan").
		Preload("KurirJemput").
		Preload("KurirAntar").
		Preload("Voucher").
		Preload("BuktiPengiriman").
		Where("id_pesanan = ?", id).
		First(&pesanan).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) || errors.Is(err, sql.ErrNoRows) {
			return nil, nil, nil
		}
		return nil, nil, err
	}

	var trx model.Transaksi
	errTrx := r.db.WithContext(ctx).Where("id_pesanan = ?", id).Order("created_at DESC").First(&trx).Error
	if errTrx != nil && !errors.Is(errTrx, gorm.ErrRecordNotFound) && !errors.Is(errTrx, sql.ErrNoRows) {
		return nil, nil, errTrx
	}

	if errors.Is(errTrx, gorm.ErrRecordNotFound) || errors.Is(errTrx, sql.ErrNoRows) {
		return &pesanan, nil, nil
	}

	return &pesanan, &trx, nil
}

func (r *pesananRepository) FindByUser(ctx context.Context, userID uuid.UUID, status *model.StatusPesanan, page, limit int) ([]model.Pesanan, int64, error) {
	var pel model.Pelanggan
	if err := r.db.WithContext(ctx).Where("id_user = ?", userID).First(&pel).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) || errors.Is(err, sql.ErrNoRows) {
			return make([]model.Pesanan, 0), 0, nil
		}
		return nil, 0, err
	}

	var total int64
	query := r.db.WithContext(ctx).Model(&model.Pesanan{}).Where("id_pelanggan = ?", pel.IDPelanggan)
	if status != nil && *status != "" {
		query = query.Where("status_pesanan = ?", *status)
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	list := make([]model.Pesanan, 0)
	offset := (page - 1) * limit
	err := query.
		Preload("Layanan").
		Preload("KurirJemput").
		Preload("KurirAntar").
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&list).Error
	if err != nil {
		return nil, 0, err
	}

	return list, total, nil
}

func (r *pesananRepository) FindAll(ctx context.Context, status *model.StatusPesanan, page, limit int) ([]model.Pesanan, int64, error) {
	var total int64
	query := r.db.WithContext(ctx).Model(&model.Pesanan{})
	if status != nil && *status != "" {
		query = query.Where("status_pesanan = ?", *status)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	list := make([]model.Pesanan, 0)
	offset := (page - 1) * limit
	err := query.
		Preload("Pelanggan").
		Preload("Pelanggan.User").
		Preload("Layanan").
		Preload("KurirJemput").
		Preload("KurirAntar").
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&list).Error
	if err != nil {
		return nil, 0, err
	}

	return list, total, nil
}

func (r *pesananRepository) FindLacak(ctx context.Context, idPesanan uuid.UUID) (*model.Pesanan, *model.Transaksi, error) {
	return r.FindByID(ctx, idPesanan)
}

func (r *pesananRepository) UpdateStatusAdmin(
	ctx context.Context,
	idPesanan uuid.UUID,
	status model.StatusPesanan,
	idKurirJemput, idKurirAntar *uuid.UUID,
) error {
	updates := map[string]any{
		"status_pesanan": status,
	}
	if status == model.StatusSelesai {
		now := time.Now()
		updates["tanggal_selesai"] = now
	}
	if idKurirJemput != nil {
		updates["id_kurir_jemput"] = *idKurirJemput
	}
	if idKurirAntar != nil {
		updates["id_kurir_antar"] = *idKurirAntar
	}

	result := r.db.WithContext(ctx).Model(&model.Pesanan{}).Where("id_pesanan = ?", idPesanan).Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return sentinel.ErrPesananNotFound
	}
	return nil
}

func (r *pesananRepository) UpdateTransaksiSnap(ctx context.Context, idTransaksi uuid.UUID, midtransOrderID, snapToken, snapURL string) error {
	return r.db.WithContext(ctx).Model(&model.Transaksi{}).
		Where("id_transaksi = ?", idTransaksi).
		Updates(map[string]any{
			"midtrans_order_id": midtransOrderID,
			"snap_token":        snapToken,
			"snap_url":          snapURL,
		}).Error
}

func (r *pesananRepository) FindPelangganByUserID(ctx context.Context, userID uuid.UUID) (*model.Pelanggan, error) {
	var pel model.Pelanggan
	err := r.db.WithContext(ctx).Preload("User").Where("id_user = ?", userID).First(&pel).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) || errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &pel, nil
}

func (r *pesananRepository) FindLayananByID(ctx context.Context, id uuid.UUID) (*model.Layanan, error) {
	var l model.Layanan
	err := r.db.WithContext(ctx).Where("id_layanan = ?", id).First(&l).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) || errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &l, nil
}

func (r *pesananRepository) FindVoucherByID(ctx context.Context, id uuid.UUID) (*model.Voucher, error) {
	var v model.Voucher
	err := r.db.WithContext(ctx).Where("id_voucher = ?", id).First(&v).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) || errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &v, nil
}
