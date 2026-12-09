package kurir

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

type KurirRepository interface {
	FindAllKurir(ctx context.Context) ([]model.User, error)
	FindKurirByStatus(ctx context.Context, isActive bool) ([]model.User, error)
	UpdateIsActive(ctx context.Context, kurirID uuid.UUID, isActive bool) error
	FindTugasHariIni(ctx context.Context, kurirID uuid.UUID, startOfDay, endOfDay time.Time) ([]model.Pesanan, error)
	FindPesananByID(ctx context.Context, pesananID uuid.UUID) (*model.Pesanan, error)
	UpdateStatusPesananTx(ctx context.Context, pesananID uuid.UUID, status model.StatusPesanan, tanggalSelesai *time.Time, bukti *model.BuktiPengiriman) error
}

type kurirRepository struct {
	db *gorm.DB
}

func NewKurirRepository(db *gorm.DB) KurirRepository {
	return &kurirRepository{db: db}
}

func (r *kurirRepository) FindAllKurir(ctx context.Context) ([]model.User, error) {
	var list []model.User
	err := r.db.WithContext(ctx).
		Where("role = ?", model.KurirRole).
		Order("nama_lengkap ASC").
		Find(&list).Error
	if err != nil {
		return nil, err
	}
	return list, nil
}

func (r *kurirRepository) FindKurirByStatus(ctx context.Context, isActive bool) ([]model.User, error) {
	var list []model.User
	err := r.db.WithContext(ctx).
		Where("role = ? AND is_active = ?", model.KurirRole, isActive).
		Order("nama_lengkap ASC").
		Find(&list).Error
	if err != nil {
		return nil, err
	}
	return list, nil
}

func (r *kurirRepository) UpdateIsActive(ctx context.Context, kurirID uuid.UUID, isActive bool) error {
	result := r.db.WithContext(ctx).
		Model(&model.User{}).
		Where("id_user = ? AND role = ?", kurirID, model.KurirRole).
		Update("is_active", isActive)

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return sentinel.ErrUserNotFound
	}
	return nil
}

func (r *kurirRepository) FindTugasHariIni(ctx context.Context, kurirID uuid.UUID, startOfDay, endOfDay time.Time) ([]model.Pesanan, error) {
	var list []model.Pesanan

	err := r.db.WithContext(ctx).
		Preload("Pelanggan").
		Preload("Pelanggan.User").
		Where(
			"(id_kurir_jemput = ? AND (status_pesanan IN ? OR (status_pesanan = ? AND updated_at >= ? AND updated_at < ?))) OR "+
				"(id_kurir_antar = ? AND (status_pesanan IN ? OR (status_pesanan = ? AND tanggal_selesai >= ? AND tanggal_selesai < ?)))",
			kurirID,
			[]model.StatusPesanan{model.StatusMenungguPenjemputan},
			model.StatusDijemput, startOfDay, endOfDay,
			kurirID,
			[]model.StatusPesanan{model.StatusSiapDiantar, model.StatusSedangDiantar},
			model.StatusSelesai, startOfDay, endOfDay,
		).
		Order("created_at ASC").
		Find(&list).Error

	if err != nil {
		return nil, err
	}
	return list, nil
}

func (r *kurirRepository) FindPesananByID(ctx context.Context, pesananID uuid.UUID) (*model.Pesanan, error) {
	var pesanan model.Pesanan
	err := r.db.WithContext(ctx).Where("id_pesanan = ?", pesananID).First(&pesanan).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) || errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &pesanan, nil
}

func (r *kurirRepository) UpdateStatusPesananTx(
	ctx context.Context,
	pesananID uuid.UUID,
	status model.StatusPesanan,
	tanggalSelesai *time.Time,
	bukti *model.BuktiPengiriman,
) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		updates := map[string]any{
			"status_pesanan": status,
		}
		if tanggalSelesai != nil {
			updates["tanggal_selesai"] = *tanggalSelesai
		}

		result := tx.Model(&model.Pesanan{}).
			Where("id_pesanan = ?", pesananID).
			Updates(updates)

		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return sentinel.ErrPesananNotFound
		}

		if bukti != nil {
			if err := tx.Create(bukti).Error; err != nil {
				return err
			}
		}

		return nil
	})
}
