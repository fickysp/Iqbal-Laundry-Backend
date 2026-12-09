package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type BuktiPengiriman struct {
	IDBukti    uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id_bukti"`
	IDPesanan  uuid.UUID `gorm:"type:uuid;index;not null" json:"id_pesanan"`
	IDKurir    uuid.UUID `gorm:"type:uuid;index;not null" json:"id_kurir"`
	Tipe       TipeTugas `gorm:"type:varchar(20);not null" json:"tipe"`
	FotoURL    string    `gorm:"type:text;not null" json:"foto_url"`
	Catatan    *string   `gorm:"type:text" json:"catatan,omitempty"`
	WaktuSerah time.Time `gorm:"type:timestamptz;not null" json:"waktu_serah"`

	Pesanan Pesanan `gorm:"foreignKey:IDPesanan;references:IDPesanan;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"-"`
	Kurir   User    `gorm:"foreignKey:IDKurir;references:IDUser;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT" json:"kurir,omitempty"`
}

func (b *BuktiPengiriman) BeforeCreate(tx *gorm.DB) (err error) {
	if b.IDBukti == uuid.Nil {
		b.IDBukti = uuid.New()
	}
	if b.WaktuSerah.IsZero() {
		b.WaktuSerah = time.Now()
	}
	return nil
}
