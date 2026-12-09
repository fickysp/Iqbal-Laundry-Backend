package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	IDUser       uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id_user"`
	Email        string    `gorm:"type:varchar(255);uniqueIndex;not null" json:"email"`
	Password     string    `gorm:"type:varchar(255);not null" json:"-"`
	NamaLengkap  string    `gorm:"type:varchar(255);not null" json:"nama_lengkap"`
	NoTelp       string    `gorm:"type:varchar(16);not null" json:"no_telp"`
	Role         Role      `gorm:"type:varchar(20);default:'user';not null" json:"role"`
	RefreshToken *string   `gorm:"type:text" json:"-"`
	IsActive     bool      `gorm:"type:boolean;default:true" json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (u *User) BeforeCreate(tx *gorm.DB) (err error) {
	if u.IDUser == uuid.Nil {
		u.IDUser = uuid.New()
	}
	if u.Role == "" {
		u.Role = UserRole
	}
	return nil
}
