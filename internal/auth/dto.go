package auth

import "github.com/google/uuid"

type LoginRequest struct {
	Email      string `json:"email" binding:"required,email"`
	Password   string `json:"password" binding:"required,min=8"`
	RememberMe bool   `json:"remember_me"`
}
type RegisterRequest struct {
	Email       string `json:"email" binding:"required,email"`
	Password    string `json:"password" binding:"required,min=8"`
	NamaLengkap string `json:"nama_lengkap" binding:"required"`
	NoTelp      string `json:"no_telp" binding:"required,max=20"`
}
type InternalRegisterRequest struct {
	Email       string `json:"email" binding:"required,email"`
	Password    string `json:"password" binding:"required,min=8"`
	NamaLengkap string `json:"nama_lengkap" binding:"required"`
	NoTelp      string `json:"no_telp" binding:"required,max=20"`
	Role        string `json:"role" binding:"required,oneof=admin kurir"`
}

type PelangganAccountResponse struct {
	IDPelanggan uuid.UUID  `json:"id_pelanggan"`
	IDUser      *uuid.UUID `json:"id_user"`
	Alamat      *string    `json:"alamat"`
	Latitude    *float64   `json:"latitude"`
	Longitude   *float64   `json:"longitude"`
}

type LoginResponse struct {
	AccessToken  string      `json:"-"`
	RefreshToken string      `json:"-"`
	ID           string      `json:"user_id"`
	Email        string      `json:"email"`
	Role         string      `json:"role"`
	Data         DataAccount `json:"data"`
}
type DataAccount struct {
	Account any `json:"account"`
}

type RefreshResponse struct {
	AccessToken string `json:"-"`
}

type DefaultResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Error   any    `json:"error,omitempty"`
	Data    any    `json:"data,omitempty"`
}
type SuccessResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

// type AdminProfile struct {
// 	IDAdmin string `json:"id_admin"`
// }

// type KurirProfile struct {
// 	IDKurir   string `json:"id_kurir"`
// 	NamaKurir string `json:"nama_kurir"`
// 	NoTelp    string `json:"no_telp"`
// }

// type PelangganProfile struct {
// 	IDPelanggan   string `json:"id_pelanggan"`
// 	NamaPelanggan string `json:"nama_pelanggan"`
// 	NoTelp        string `json:"no_telp"`
// 	Alamat        string `json:"alamat"`
// }
