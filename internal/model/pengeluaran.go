package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type Pengeluaran struct {
	IDPengeluaran uuid.UUID           `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id_pengeluaran"`
	Kategori      KategoriPengeluaran `gorm:"type:varchar(50);index;not null;default:'operasional'" json:"kategori"`
	Deskripsi     string              `gorm:"type:varchar(255);not null" json:"deskripsi"`
	Nominal       decimal.Decimal     `gorm:"type:decimal(12,2);not null" json:"nominal"`
	Tanggal       time.Time           `gorm:"type:timestamptz;not null;default:CURRENT_TIMESTAMP" json:"tanggal"`
}

func (p *Pengeluaran) BeforeCreate(tx *gorm.DB) (err error) {
	if p.IDPengeluaran == uuid.Nil {
		p.IDPengeluaran = uuid.New()
	}
	return nil
}
