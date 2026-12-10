package pengeluaran

import (
	"time"

	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/model"
	"github.com/shopspring/decimal"
)

type DefaultResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
	Error   any    `json:"error,omitempty"`
}

type CreatePengeluaranRequest struct {
	Kategori  model.KategoriPengeluaran `json:"kategori" binding:"required,oneof=bensin_kurir tenaga_kurir bahan_laundry operasional"`
	Deskripsi string                    `json:"deskripsi" binding:"required,max=255"`
	Nominal   decimal.Decimal           `json:"nominal" binding:"required"`
	Tanggal   *time.Time                `json:"tanggal" binding:"omitempty"`
}

type UpdatePengeluaranRequest struct {
	Kategori  *model.KategoriPengeluaran `json:"kategori" binding:"omitempty,oneof=bensin_kurir tenaga_kurir bahan_laundry operasional"`
	Deskripsi *string                    `json:"deskripsi" binding:"omitempty,max=255"`
	Nominal   *decimal.Decimal           `json:"nominal" binding:"omitempty"`
	Tanggal   *time.Time                 `json:"tanggal" binding:"omitempty"`
}

type RingkasanLogistikBulananResponse struct {
	Bulan                 string          `json:"bulan"`
	TotalBiayaBensin      decimal.Decimal `json:"total_biaya_bensin"`
	TotalBiayaTenagaKurir decimal.Decimal `json:"total_biaya_tenaga_kurir"`
	TotalBiayaLogistik    decimal.Decimal `json:"total_biaya_logistik"`
}
