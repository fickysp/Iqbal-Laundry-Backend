package voucher

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type VoucherCreateRequest struct {
	Kode         string          `json:"kode" binding:"required,max=255"`
	NilaiDiskon  decimal.Decimal `json:"nilai_diskon" binding:"required"`
	TanggalMulai time.Time       `json:"tanggal_mulai" binding:"required"`
	TanggalAkhir time.Time       `json:"tanggal_akhir" binding:"required"`
}

type UpdateVoucherRequest struct {
	Kode         *string          `json:"kode" binding:"omitempty,max=255"`
	NilaiDiskon  *decimal.Decimal `json:"nilai_diskon" binding:"omitempty"`
	TanggalMulai *time.Time       `json:"tanggal_mulai" binding:"omitempty"`
	TanggalAkhir *time.Time       `json:"tanggal_akhir" binding:"omitempty"`
}

type VoucherValidateRequest struct {
	Kode         string          `json:"kode" binding:"required"`
	TotalBelanja decimal.Decimal `json:"total_belanja" binding:"required"`
}

type VoucherValidateResponse struct {
	IDVoucher   uuid.UUID       `json:"id_voucher"`
	Kode        string          `json:"kode"`
	NilaiDiskon decimal.Decimal `json:"nilai_diskon"`
	Valid       bool            `json:"valid"`
}
