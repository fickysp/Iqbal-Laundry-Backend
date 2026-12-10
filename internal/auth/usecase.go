package auth

import (
	"context"
	"errors"
	"log/slog"

	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/model"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/pkg/bcrypt"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/pkg/jwt"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/pkg/sentinel"
	"github.com/google/uuid"
)

type AuthUsecase interface {
	Login(ctx context.Context, jwtSecret, refreshSecret string, req LoginRequest) (*LoginResponse, error)
	UserRegister(ctx context.Context, req RegisterRequest) (*LoginResponse, error)
	InternalRegister(ctx context.Context, req InternalRegisterRequest) (*LoginResponse, error)
	Logout(ctx context.Context, userId uuid.UUID) error
	Refresh(ctx context.Context, token, jwtSecret, refreshSecret string) (*RefreshResponse, error)
}

type PelangganRepo interface {
	RegistrasiPelanggan(ctx context.Context, pel *model.Pelanggan) error
	RegistrasiPelangganTx(ctx context.Context, user *model.User, pel *model.Pelanggan) error
	FindPelangganByUserID(ctx context.Context, userID uuid.UUID) (*model.Pelanggan, error)
}

type authUsecase struct {
	pelangganRepo PelangganRepo
	authRepo      AuthRepository
}

func NewAuthUsecase(pr PelangganRepo, ar AuthRepository) AuthUsecase {
	return &authUsecase{
		pelangganRepo: pr,
		authRepo:      ar,
	}
}

func (u *authUsecase) Login(ctx context.Context, jwtSecret, refreshSecret string, req LoginRequest) (*LoginResponse, error) {
	user, err := u.authRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		slog.Error("gagal mencari user berdasarkan email", "error", err, "email", req.Email)
		return nil, sentinel.ErrInternalServerError
	}
	if user == nil {
		slog.Warn("login gagal: user tidak ditemukan", "email", req.Email)
		return nil, sentinel.ErrInvalidCredentials
	}

	if !bcrypt.CheckPassword(user.Password, req.Password) {
		return nil, sentinel.ErrInvalidCredentials
	}

	var accountData any
	accountData = user

	if user.Role == model.UserRole {
		pelanggan, err := u.pelangganRepo.FindPelangganByUserID(ctx, user.IDUser)
		if err != nil {
			slog.Error("gagal mengambil data pelanggan", "error", err, "id_user", user.IDUser.String())
			return nil, errors.New("gagal mengambil data pelanggan")
		}
		if pelanggan != nil {
			accountData = &PelangganAccountResponse{
				IDPelanggan: pelanggan.IDPelanggan,
				IDUser:      pelanggan.UserID,
				Alamat:      pelanggan.Alamat,
				Latitude:    pelanggan.Latitude,
				Longitude:   pelanggan.Longitude,
			}
		} else {
			accountData = nil
		}
	}

	data := &DataAccount{
		Account: accountData,
	}

	accessToken, err := jwt.GenerateAccessToken(user.IDUser.String(), string(user.Role), user.UpdatedAt, jwtSecret)
	if err != nil {
		slog.Error("gagal membuat access token", "error", err)
		return nil, sentinel.ErrInternalServerError
	}

	refreshToken, err := jwt.GenerateRefreshToken(user.IDUser.String(), string(user.Role), user.UpdatedAt, refreshSecret, req.RememberMe)
	if err != nil {
		slog.Error("gagal membuat refresh token", "error", err)
		return nil, sentinel.ErrInternalServerError
	}

	if err := u.authRepo.UpdateRefreshToken(ctx, user.IDUser, refreshToken); err != nil {
		slog.Error("gagal menyimpan refresh token", "error", err)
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

func (u *authUsecase) UserRegister(ctx context.Context, req RegisterRequest) (*LoginResponse, error) {
	result, err := u.authRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		return nil, err
	}
	if result != nil {
		return nil, sentinel.ErrEmailIsUsed
	}

	existingPhone, err := u.authRepo.FindByNoTelp(ctx, req.NoTelp)
	if err != nil {
		return nil, err
	}
	if existingPhone != nil {
		return nil, sentinel.ErrPhoneIsUsed
	}

	passwordHash, err := bcrypt.HashPassword(req.Password)
	if err != nil {
		slog.Error("gagal melakukan hash password", "error", err, "email", req.Email)
		return nil, err
	}

	user := &model.User{
		Email:       req.Email,
		Password:    passwordHash,
		NamaLengkap: req.NamaLengkap,
		NoTelp:      req.NoTelp,
		Role:        model.UserRole,
	}

	pelanggan := &model.Pelanggan{}

	if err := u.pelangganRepo.RegistrasiPelangganTx(ctx, user, pelanggan); err != nil {
		slog.Error("gagal mendaftarkan pengguna dan pelanggan", "error", err, "email", req.Email)
		return nil, err
	}

	return &LoginResponse{
		ID:    user.IDUser.String(),
		Email: user.Email,
		Role:  string(user.Role),
		Data: DataAccount{
			Account: &PelangganAccountResponse{
				IDPelanggan: pelanggan.IDPelanggan,
				IDUser:      pelanggan.UserID,
				Alamat:      pelanggan.Alamat,
				Latitude:    pelanggan.Latitude,
				Longitude:   pelanggan.Longitude,
			},
		},
	}, nil
}

func (u *authUsecase) InternalRegister(ctx context.Context, req InternalRegisterRequest) (*LoginResponse, error) {
	result, err := u.authRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		return nil, err
	}
	if result != nil {
		return nil, sentinel.ErrEmailIsUsed
	}

	existingPhone, err := u.authRepo.FindByNoTelp(ctx, req.NoTelp)
	if err != nil {
		return nil, err
	}
	if existingPhone != nil {
		return nil, sentinel.ErrPhoneIsUsed
	}

	passwordHash, err := bcrypt.HashPassword(req.Password)
	if err != nil {
		slog.Error("gagal melakukan hash password", "error", err, "email", req.Email)
		return nil, err
	}

	user := &model.User{
		Email:       req.Email,
		Password:    passwordHash,
		NamaLengkap: req.NamaLengkap,
		NoTelp:      req.NoTelp,
		Role:        model.Role(req.Role),
	}

	if err := u.authRepo.Create(ctx, user); err != nil {
		slog.Error("gagal mendaftarkan "+string(user.Role), "error", err, "email", req.Email)
		return nil, err
	}

	return &LoginResponse{
		ID:    user.IDUser.String(),
		Email: user.Email,
		Role:  string(user.Role),
		Data: DataAccount{
			Account: nil,
		},
	}, nil
}

func (u *authUsecase) Logout(ctx context.Context, userId uuid.UUID) error {
	return u.authRepo.Logout(ctx, userId)
}

func (u *authUsecase) Refresh(ctx context.Context, token, jwtSecret, refreshSecret string) (*RefreshResponse, error) {
	claims, err := jwt.ValidateAuthToken(token, refreshSecret)
	if err != nil {
		slog.Warn("refresh token tidak valid atau kedaluwarsa", "error", err)
		return nil, sentinel.ErrUnauthorized
	}

	if claims.Type != "refresh_token" {
		slog.Warn("tipe token tidak valid, harus refresh token", "id_user", claims.IDUser)
		return nil, sentinel.ErrUnauthorized
	}

	user, err := u.authRepo.FindById(ctx, claims.IDUser)
	if err != nil {
		slog.Error("gagal mencari user saat refresh token", "error", err, "id_user", claims.IDUser)
		return nil, sentinel.ErrInternalServerError
	}
	if user == nil {
		slog.Warn("user tidak ditemukan", "id_user", claims.IDUser)
		return nil, sentinel.ErrUserNotFound
	}

	if user.RefreshToken == nil || *user.RefreshToken != token || user.UpdatedAt.UTC().UnixMicro() != claims.UpdatedAt {
		slog.Warn("token tidak valid atau data user telah berubah", "id_user", claims.IDUser)
		return nil, sentinel.ErrUnauthorized
	}

	accessToken, err := jwt.GenerateAccessToken(user.IDUser.String(), string(user.Role), user.UpdatedAt, jwtSecret)
	if err != nil {
		slog.Error("gagal generate access token baru", "error", err, "id_user", user.IDUser.String())
		return nil, sentinel.ErrInternalServerError
	}

	return &RefreshResponse{
		AccessToken: accessToken,
	}, nil
}
