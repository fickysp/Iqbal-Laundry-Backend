package pelanggan

import (
	"context"

	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/model"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PelangganRepository interface {
	RegistrasiPelanggan(ctx context.Context, pel *model.Pelanggan) error
	RegistrasiPelangganTx(ctx context.Context, user *model.User, pel *model.Pelanggan) error
	FindPelangganByUserID(ctx context.Context, userID uuid.UUID) (*model.Pelanggan, error)
	UpdateProfileTx(ctx context.Context, userID uuid.UUID, namaLengkap, noTelp, alamat *string, lat, long *float64) error
}

type pelangganRepo struct {
	db *gorm.DB
}

func NewPelangganRepository(db *gorm.DB) PelangganRepository {
	return &pelangganRepo{
		db: db,
	}
}

func (r *pelangganRepo) RegistrasiPelangganTx(ctx context.Context, user *model.User, pel *model.Pelanggan) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(user).Error; err != nil {
			return err
		}

		pel.UserID = &user.IDUser

		if err := tx.Create(pel).Error; err != nil {
			return err
		}

		return nil
	})
}

func (r *pelangganRepo) RegistrasiPelanggan(ctx context.Context, pel *model.Pelanggan) error {
	return r.db.WithContext(ctx).Create(pel).Error
}

func (r *pelangganRepo) FindPelangganByUserID(ctx context.Context, userID uuid.UUID) (*model.Pelanggan, error) {
	var pelanggan model.Pelanggan
	err := r.db.WithContext(ctx).Preload("User").Where("id_user = ?", userID).First(&pelanggan).Error
	if err != nil {
		return nil, err
	}
	return &pelanggan, nil
}

func (r *pelangganRepo) UpdateProfileTx(ctx context.Context, userID uuid.UUID, namaLengkap, noTelp, alamat *string, lat, long *float64) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		userUpdates := make(map[string]any)
		if namaLengkap != nil {
			userUpdates["nama_lengkap"] = *namaLengkap
		}
		if noTelp != nil {
			userUpdates["no_telp"] = *noTelp
		}
		if len(userUpdates) > 0 {
			if err := tx.Model(&model.User{}).Where("id_user = ?", userID).Updates(userUpdates).Error; err != nil {
				return err
			}
		}

		pelUpdates := make(map[string]any)
		if alamat != nil {
			pelUpdates["alamat"] = *alamat
		}
		if lat != nil {
			pelUpdates["latitude"] = *lat
		}
		if long != nil {
			pelUpdates["longitude"] = *long
		}
		if len(pelUpdates) > 0 {
			if err := tx.Model(&model.Pelanggan{}).Where("id_user = ?", userID).Updates(pelUpdates).Error; err != nil {
				return err
			}
		}

		return nil
	})
}
