package model

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Admin struct {
	IDAdmin uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id"`
	UserID  uuid.UUID `gorm:"column:id_user;type:uuid;uniqueIndex;not null" json:"id_user"`
	User    User      `gorm:"foreignKey:UserID;references:IDUser;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"user,omitempty"`
}

func (a *Admin) BeforeCreate(tx *gorm.DB) (err error) {
	if a.IDAdmin == uuid.Nil {
		a.IDAdmin = uuid.New()
	}
	return nil
}
