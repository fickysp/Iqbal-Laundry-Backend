package auth

import (
	"context"
	"errors"
	"log/slog"

	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/accounts"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/model"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/pkg/bcrypt"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/pkg/jwt"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/pkg/sentinel"
)

type AuthUsecase interface {
	Login(ctx context.Context, jwtSecret, refreshSecret string, req LoginRequest) (*LoginResponse, error)
}
type authUsecase struct {
	accountRepo accounts.AccountRepository
	authRepo    AuthRepository
}

func NewAuthUsecase(accR accounts.AccountRepository, ar AuthRepository) AuthUsecase {
	return &authUsecase{
		accountRepo: accR,
		authRepo:    ar,
	}
}

func (u *authUsecase) Login(ctx context.Context, jwtSecret, refreshSecret string, req LoginRequest) (*LoginResponse, error) {
	user, err := u.authRepo.FindByEmail(ctx, req.Email)
	if user == nil && err != nil {
		return nil, sentinel.ErrInternalServerError
	} else if user == nil && err == nil {
		slog.Warn("login failed: user not found", "email", req.Email)
		return nil, sentinel.ErrUserNotFound
	}

	if !bcrypt.CheckPassword(user.Password, req.Password) {
		return nil, sentinel.ErrInvalidCredentials
	}

	var accountData any
	var accountID string

	switch user.Role {
	case model.AdminRole:
		admin, err := u.accountRepo.FindAdminByUserID(ctx, user.IDUser)
		if err == nil && admin != nil {
			accountData = admin
			accountID = admin.IDAdmin.String()
		}
	case model.KurirRole:
		kurir, err := u.accountRepo.FindKurirByUserID(ctx, user.IDUser)
		if err == nil && kurir != nil {
			accountData = kurir
			accountID = kurir.IDKurir.String()
		}
	default:
		pelanggan, err := u.accountRepo.FindPelangganByUserID(ctx, user.IDUser)
		if err != nil {
			slog.Error("gagal mengambil data pelanggan: ", "error", err,
				slog.String("id_user", user.IDUser.String()))
			return nil, errors.New("Gagal mengambil data pelanggan")
		}
		accountData = pelanggan
		accountID = pelanggan.IDPelanggan.String()
	}

	data := &DataAccount{
		Account: accountData,
	}

	accessToken, err := jwt.GenerateAccessToken(user.IDUser.String(), accountID, string(user.Role), jwtSecret)
	if err != nil {
		slog.Error("gagal membuat access token: ", "error", err)
		return nil, sentinel.ErrInternalServerError
	}

	refreshToken, err := jwt.GenerateRefreshToken(user.IDUser.String(), refreshSecret)
	if err != nil {
		slog.Error("gagal membuat refresh token: ", "error", err)
		return nil, sentinel.ErrInternalServerError
	}

	if err := u.authRepo.UpdateRefreshToken(ctx, user.IDUser, refreshToken); err != nil {
		slog.Error("gagal menyimpan refresh token: ", "error", err)
		return nil, sentinel.ErrInternalServerError
	}

	return &LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ID:           user.IDUser.String(),
		Email:        user.Email,
		Role:         string(user.Role),
		Data:         *data,
	}, nil
}
