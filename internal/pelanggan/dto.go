package pelanggan

import "github.com/google/uuid"

type PelangganResponse struct {
	IDPelanggan uuid.UUID `json:"id_pelanggan"`
	NamaLengkap string    `json:"nama_lengkap"`
	Email       string    `json:"email"`
	NoTelp      string    `json:"no_telp"`
	Alamat      *string   `json:"alamat,omitempty"`
	Latitude    *float64  `json:"latitude,omitempty"`
	Longitude   *float64  `json:"longitude,omitempty"`
}

type UpdatePelangganProfileRequest struct {
	NamaLengkap *string  `json:"nama_lengkap" binding:"omitempty,max=255"`
	NoTelp      *string  `json:"no_telp" binding:"omitempty,max=20"`
	Alamat      *string  `json:"alamat" binding:"omitempty"`
	Latitude    *float64 `json:"latitude" binding:"omitempty"`
	Longitude   *float64 `json:"longitude" binding:"omitempty"`
}
