package model

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Pelanggan struct {
	IDPelanggan uuid.UUID  `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id_pelanggan"`
	UserID      *uuid.UUID `gorm:"column:id_user;type:uuid;uniqueIndex" json:"id_user"`
	NamaTamu    *string    `gorm:"type:varchar(255)" json:"nama_tamu,omitempty"`
	NoTelp      *string    `gorm:"type:varchar(20)" json:"no_telp,omitempty"`
	Alamat      *string    `gorm:"type:text" json:"alamat,omitempty"`
	Latitude    *float64   `gorm:"type:decimal(10,8)" json:"latitude,omitempty"`
	Longitude   *float64   `gorm:"type:decimal(11,8)" json:"longitude,omitempty"`
	User        *User      `gorm:"foreignKey:UserID;references:IDUser;constraint:OnUpdate:CASCADE,OnDelete:SET NULL" json:"user,omitempty"`
}

func (p *Pelanggan) BeforeCreate(tx *gorm.DB) (err error) {
	if p.IDPelanggan == uuid.Nil {
		p.IDPelanggan = uuid.New()
	}
	return nil
}
