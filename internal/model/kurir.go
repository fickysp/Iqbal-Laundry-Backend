package model

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Kurir struct {
	IDKurir   uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	UserID    uuid.UUID `gorm:"column:id_user;type:uuid;uniqueIndex;not null" json:"id_user"`
	NamaKurir string    `gorm:"type:varchar(255);not null" json:"nama_kurir"`
	NoTelp    string    `gorm:"type:varchar(16);not null" json:"no_telp"`
	User      User      `gorm:"foreignKey:UserID;references:IDUser;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"user,omitempty"`
}

func (k *Kurir) BeforeCreate(tx *gorm.DB) (err error) {
	if k.IDKurir == uuid.Nil {
		k.IDKurir = uuid.New()
	}
	return nil
}
