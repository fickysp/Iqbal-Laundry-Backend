package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Notifikasi struct {
	IDNotifikasi uuid.UUID        `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id_notifikasi"`
	UserID       uuid.UUID        `gorm:"column:id_user;type:uuid;index;not null" json:"id_user"`
	Tipe         NotificationType `gorm:"type:varchar(50);not null" json:"tipe"`
	Judul        string           `gorm:"type:varchar(255);not null" json:"judul"`
	Pesan        string           `gorm:"type:text;not null" json:"pesan"`
	IDReference  *uuid.UUID       `gorm:"type:uuid" json:"id_reference,omitempty"`
	IsRead       bool             `gorm:"type:boolean;not null;default:false" json:"is_read"`
	CreatedAt    time.Time        `json:"created_at"`

	User User `gorm:"foreignKey:UserID;references:IDUser;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"user,omitempty"`
}

func (n *Notifikasi) BeforeCreate(tx *gorm.DB) (err error) {
	if n.IDNotifikasi == uuid.Nil {
		n.IDNotifikasi = uuid.New()
	}
	return nil
}
