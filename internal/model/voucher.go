package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type Voucher struct {
	IDVoucher    uuid.UUID       `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id_voucher"`
	Kode         string          `gorm:"type:varchar(255);not null;index" json:"kode"`
	NilaiDiskon  decimal.Decimal `gorm:"type:decimal(12,2);not null" json:"nilai_diskon"`
	TanggalMulai time.Time       `gorm:"type:timestamptz;not null" json:"tanggal_mulai"`
	TanggalAkhir time.Time       `gorm:"type:timestamptz;not null" json:"tanggal_akhir"`
}

func (v *Voucher) BeforeCreate(tx *gorm.DB) (err error) {
	if v.IDVoucher == uuid.Nil {
		v.IDVoucher = uuid.New()
	}
	return nil
}
