package transaksi

import (
	"time"

	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/model"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type KonfirmasiKasirRequest struct {
	MetodePembayaran string  `json:"metode_pembayaran" binding:"required,max=100"`
	Catatan          *string `json:"catatan" binding:"omitempty,max=255"`
}

type CreateSnapRequest struct {
	ForceNew        bool     `json:"force_new"`
	EnabledPayments []string `json:"enabled_payments" binding:"omitempty"`
}

type MidtransConfigResponse struct {
	ClientKey    string `json:"client_key"`
	IsProduction bool   `json:"is_production"`
	SnapJSURL    string `json:"snap_js_url"`
}

type TransaksiResponse struct {
	IDTransaksi      uuid.UUID              `json:"id_transaksi"`
	IDPesanan        uuid.UUID              `json:"id_pesanan"`
	Nominal          decimal.Decimal        `json:"nominal"`
	MetodePembayaran *string                `json:"metode_pembayaran,omitempty"`
	StatusPembayaran model.StatusPembayaran `json:"status_pembayaran"`
	MidtransOrderID  string                 `json:"midtrans_order_id,omitempty"`
	SnapToken        string                 `json:"snap_token,omitempty"`
	SnapURL          string                 `json:"snap_url,omitempty"`
	WaktuBayar       *time.Time             `json:"waktu_bayar,omitempty"`
	CreatedAt        time.Time              `json:"created_at"`
	UpdatedAt        time.Time              `json:"updated_at"`
}
