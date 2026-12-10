package database

import (
	"errors"
	"log/slog"
	"strings"

	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/model"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/pkg/bcrypt"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type seedAccount struct {
	Email       string
	Password    string
	NamaLengkap string
	NoTelp      string
	Role        model.Role
	Alamat      string
	Latitude    float64
	Longitude   float64
}

// Seed populates idempotent test accounts (admin, kurir, user) and sample laundry services.
func Seed(db *gorm.DB) error {
	accounts := []seedAccount{
		{
			Email:       "admin@iqballaundry.com",
			Password:    "Password123!",
			NamaLengkap: "Admin Iqbal Laundry",
			NoTelp:      "081111111111",
			Role:        model.AdminRole,
		},
		{
			Email:       "kurir@iqballaundry.com",
			Password:    "Password123!",
			NamaLengkap: "Joko Susilo",
			NoTelp:      "081987654321",
			Role:        model.KurirRole,
		},
		{
			Email:       "user@iqballaundry.com",
			Password:    "Password123!",
			NamaLengkap: "Budi Santoso",
			NoTelp:      "081234567890",
			Role:        model.UserRole,
			Alamat:      "Jl. Merdeka No. 10, Bandung",
			Latitude:    -6.917464,
			Longitude:   107.619123,
		},
	}

	for _, acc := range accounts {
		var existing model.User
		err := db.Where("email = ?", acc.Email).First(&existing).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		if errors.Is(err, gorm.ErrRecordNotFound) {
			hashed, hashErr := bcrypt.HashPassword(acc.Password)
			if hashErr != nil {
				return hashErr
			}

			txErr := db.Transaction(func(tx *gorm.DB) error {
				user := &model.User{
					Email:       acc.Email,
					Password:    hashed,
					NamaLengkap: acc.NamaLengkap,
					NoTelp:      acc.NoTelp,
					Role:        acc.Role,
					IsActive:    true,
				}
				if err := tx.Create(user).Error; err != nil {
					return err
				}

				if acc.Role == model.UserRole {
					alamat := acc.Alamat
					lat := acc.Latitude
					lng := acc.Longitude
					pel := &model.Pelanggan{
						UserID:    &user.IDUser,
						Alamat:    &alamat,
						Latitude:  &lat,
						Longitude: &lng,
					}
					if err := tx.Create(pel).Error; err != nil {
						return err
					}
				}
				return nil
			})
			if txErr != nil {
				return txErr
			}
			slog.Info("Seed akun uji coba dibuat", "email", acc.Email, "role", acc.Role)
			continue
		}

		if acc.Role == model.UserRole {
			var existingPel model.Pelanggan
			pelErr := db.Where("id_user = ?", existing.IDUser).First(&existingPel).Error
			if errors.Is(pelErr, gorm.ErrRecordNotFound) {
				alamat := acc.Alamat
				lat := acc.Latitude
				lng := acc.Longitude
				pel := &model.Pelanggan{
					UserID:    &existing.IDUser,
					Alamat:    &alamat,
					Latitude:  &lat,
					Longitude: &lng,
				}
				if err := db.Create(pel).Error; err != nil {
					return err
				}
				slog.Info("Seed profil pelanggan dilengkapi untuk user existing", "email", acc.Email)
			} else if pelErr != nil {
				return pelErr
			}
		}
	}

	services := []model.Layanan{
		{
			JenisLayanan: "Cuci Komplit Reguler (Cuci + Kering + Setrika)",
			Tarif:        decimal.NewFromInt(8000),
		},
		{
			JenisLayanan: "Cuci Kering Lipat",
			Tarif:        decimal.NewFromInt(6000),
		},
		{
			JenisLayanan: "Setrika Saja",
			Tarif:        decimal.NewFromInt(5000),
		},
	}

	for _, svc := range services {
		var existingSvc model.Layanan
		err := db.Where("LOWER(jenis_layanan) = ?", strings.ToLower(svc.JenisLayanan)).First(&existingSvc).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if errors.Is(err, gorm.ErrRecordNotFound) {
			item := svc
			if err := db.Create(&item).Error; err != nil {
				return err
			}
			slog.Info("Seed layanan dibuat", "jenis_layanan", svc.JenisLayanan)
		}
	}

	slog.Info("Proses seeding selesai")
	return nil
}
