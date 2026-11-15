package model

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Pelanggan struct {
	IDPelanggan   uuid.UUID  `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	UserID        *uuid.UUID `gorm:"column:id_user;type:uuid;uniqueIndex" json:"user_id"`
	NamaPelanggan string     `gorm:"type:varchar(255);not null" json:"nama_pelanggan"`
	NoTelp        string     `gorm:"type:varchar(16);not null" json:"no_telp"`
	Alamat        string     `gorm:"type:text;not null" json:"alamat"`
	User          *User      `gorm:"foreignKey:UserID;references:IDUser;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"user,omitempty"`
}

func (p *Pelanggan) BeforeCreate(tx *gorm.DB) (err error) {
	if p.IDPelanggan == uuid.Nil {
		p.IDPelanggan = uuid.New()
	}
	return nil
}
