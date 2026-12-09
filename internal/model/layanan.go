package model

import (
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type Layanan struct {
	IDLayanan    uuid.UUID       `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id_layanan"`
	JenisLayanan string          `gorm:"type:varchar(255);not null" json:"jenis_layanan"`
	Tarif        decimal.Decimal `gorm:"type:decimal(12,2);not null" json:"tarif"`
}

func (l *Layanan) BeforeCreate(tx *gorm.DB) (err error) {
	if l.IDLayanan == uuid.Nil {
		l.IDLayanan = uuid.New()
	}
	return nil
}
