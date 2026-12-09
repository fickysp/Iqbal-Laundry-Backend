package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type Pesanan struct {
	IDPesanan      uuid.UUID        `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id_pesanan"`
	IDPelanggan    uuid.UUID        `gorm:"type:uuid;index;not null" json:"id_pelanggan"`
	IDKurirJemput  *uuid.UUID       `gorm:"type:uuid;index" json:"id_kurir_jemput,omitempty"`
	IDKurirAntar   *uuid.UUID       `gorm:"type:uuid;index" json:"id_kurir_antar,omitempty"`
	IDLayanan      uuid.UUID        `gorm:"type:uuid;index;not null" json:"id_layanan"`
	IDVoucher      *uuid.UUID       `gorm:"type:uuid;index" json:"id_voucher,omitempty"`
	JenisCucian    string           `gorm:"type:varchar(100);not null" json:"jenis_cucian"`
	Berat          *float64         `gorm:"type:decimal(8,2)" json:"berat,omitempty"`
	TotalHarga     *decimal.Decimal `gorm:"type:decimal(12,2);default:0" json:"total_harga"`
	StatusPesanan  StatusPesanan    `gorm:"type:varchar(50);default:'menunggu_penjemputan';not null" json:"status_pesanan"`
	TanggalSelesai *time.Time       `gorm:"type:timestamptz" json:"tanggal_selesai,omitempty"`
	AlamatJemput    string            `gorm:"type:text;not null" json:"alamat_jemput"`
	Latitude        *float64          `gorm:"type:decimal(10,8)" json:"latitude,omitempty"`
	Longitude       *float64          `gorm:"type:decimal(11,8)" json:"longitude,omitempty"`
	JarakKm         *float64          `gorm:"type:decimal(8,2)" json:"jarak_km,omitempty"`
	BiayaLogistik   decimal.Decimal   `gorm:"type:decimal(12,2);default:0;not null" json:"biaya_logistik"`
	BuktiPengiriman []BuktiPengiriman `gorm:"foreignKey:IDPesanan;references:IDPesanan" json:"bukti_pengiriman,omitempty"`
	CreatedAt       time.Time         `json:"created_at"`
	UpdatedAt       time.Time         `json:"updated_at"`

	Pelanggan   Pelanggan `gorm:"foreignKey:IDPelanggan;references:IDPelanggan;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT" json:"pelanggan,omitempty"`
	Layanan     Layanan   `gorm:"foreignKey:IDLayanan;references:IDLayanan;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT" json:"layanan,omitempty"`
	KurirJemput *User     `gorm:"foreignKey:IDKurirJemput;references:IDUser;constraint:OnUpdate:CASCADE,OnDelete:SET NULL" json:"kurir_jemput,omitempty"`
	KurirAntar  *User     `gorm:"foreignKey:IDKurirAntar;references:IDUser;constraint:OnUpdate:CASCADE,OnDelete:SET NULL" json:"kurir_antar,omitempty"`
	Voucher     *Voucher  `gorm:"foreignKey:IDVoucher;references:IDVoucher;constraint:OnUpdate:CASCADE,OnDelete:SET NULL" json:"voucher,omitempty"`
}

func (p *Pesanan) BeforeCreate(tx *gorm.DB) (err error) {
	if p.IDPesanan == uuid.Nil {
		p.IDPesanan = uuid.New()
	}
	if p.StatusPesanan == "" {
		p.StatusPesanan = StatusMenungguPenjemputan
	}
	return nil
}
