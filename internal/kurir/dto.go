package kurir

import (
	"time"

	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/model"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type DefaultResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
	Error   any    `json:"error,omitempty"`
}

type UpdateStatusAktifRequest struct {
	IsActive *bool `json:"is_active" binding:"required"`
}

type UpdateStatusPesananRequest struct {
	StatusPesanan string  `form:"status_pesanan" binding:"required,oneof=dijemput sedang_diantar selesai"`
	Catatan       *string `form:"catatan" binding:"omitempty,max=500"`
}

type KurirListResponse struct {
	IDUser      uuid.UUID `json:"id_user"`
	NamaLengkap string    `json:"nama_lengkap"`
	Email       string    `json:"email"`
	NoTelp      string    `json:"no_telp"`
	IsActive    bool      `json:"is_active"`
}

type TugasKurirResponse struct {
	IDPesanan     uuid.UUID           `json:"id_pesanan"`
	JenisTugas    model.TipeTugas     `json:"jenis_tugas"`
	StatusPesanan model.StatusPesanan `json:"status_pesanan"`
	JenisCucian   string              `json:"jenis_cucian"`
	Berat         *float64            `json:"berat,omitempty"`
	TotalHarga    *decimal.Decimal    `json:"total_harga"`
	NamaPelanggan string              `json:"nama_pelanggan"`
	NoTelp        string              `json:"no_telp"`
	Alamat        string              `json:"alamat"`
	Latitude      *float64            `json:"latitude,omitempty"`
	Longitude     *float64            `json:"longitude,omitempty"`
	CreatedAt     time.Time           `json:"created_at"`
}
