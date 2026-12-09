package pelanggan

import (
	"context"
	"errors"
	"log/slog"

	"github.com/fickysp/Iqbal-Laundry-Backend.git/pkg/sentinel"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PelangganUsecase interface {
	GetProfile(ctx context.Context, userID uuid.UUID) (*PelangganResponse, error)
	UpdateProfile(ctx context.Context, userID uuid.UUID, req UpdatePelangganProfileRequest) (*PelangganResponse, error)
}

type pelangganUsecase struct {
	repo PelangganRepository
}

func NewPelangganUsecase(repo PelangganRepository) PelangganUsecase {
	return &pelangganUsecase{repo: repo}
}

func (u *pelangganUsecase) GetProfile(ctx context.Context, userID uuid.UUID) (*PelangganResponse, error) {
	pel, err := u.repo.FindPelangganByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, sentinel.ErrUserNotFound
		}
		slog.Error("gagal mengambil profil pelanggan", "error", err, "user_id", userID)
		return nil, sentinel.ErrInternalServerError
	}

	nama := ""
	email := ""
	noTelp := ""
	if pel.User != nil {
		nama = pel.User.NamaLengkap
		email = pel.User.Email
		noTelp = pel.User.NoTelp
	}

	return &PelangganResponse{
		IDPelanggan: pel.IDPelanggan,
		NamaLengkap: nama,
		Email:       email,
		NoTelp:      noTelp,
		Alamat:      pel.Alamat,
		Latitude:    pel.Latitude,
		Longitude:   pel.Longitude,
	}, nil
}

func (u *pelangganUsecase) UpdateProfile(ctx context.Context, userID uuid.UUID, req UpdatePelangganProfileRequest) (*PelangganResponse, error) {
	err := u.repo.UpdateProfileTx(ctx, userID, req.NamaLengkap, req.NoTelp, req.Alamat, req.Latitude, req.Longitude)
	if err != nil {
		slog.Error("gagal memperbarui profil pelanggan", "error", err, "user_id", userID)
		return nil, sentinel.ErrInternalServerError
	}

	return u.GetProfile(ctx, userID)
}
