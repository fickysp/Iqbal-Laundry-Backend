package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type Transaksi struct {
	IDTransaksi      uuid.UUID        `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id_transaksi"`
	IDPesanan        uuid.UUID        `gorm:"type:uuid;index;not null" json:"id_pesanan"`
	Nominal          decimal.Decimal  `gorm:"type:decimal(12,2);not null" json:"nominal"`
	MetodePembayaran *string          `gorm:"type:varchar(100)" json:"metode_pembayaran,omitempty"`
	StatusPembayaran StatusPembayaran `gorm:"type:varchar(50);default:'pending';not null" json:"status_pembayaran"`
	MidtransOrderID  string           `gorm:"type:varchar(100);index" json:"midtrans_order_id,omitempty"`
	SnapToken        string           `gorm:"type:text" json:"snap_token,omitempty"`
	SnapURL          string           `gorm:"type:text" json:"snap_url,omitempty"`
	WaktuBayar       *time.Time       `gorm:"type:timestamptz" json:"waktu_bayar,omitempty"`
	CreatedAt        time.Time        `json:"created_at"`
	UpdatedAt        time.Time        `json:"updated_at"`

	Pesanan Pesanan `gorm:"foreignKey:IDPesanan;references:IDPesanan;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT" json:"pesanan,omitempty"`
}

func (t *Transaksi) BeforeCreate(tx *gorm.DB) (err error) {
	if t.IDTransaksi == uuid.Nil {
		t.IDTransaksi = uuid.New()
	}
	if t.StatusPembayaran == "" {
		t.StatusPembayaran = PembayaranPending
	}
	return nil
}
