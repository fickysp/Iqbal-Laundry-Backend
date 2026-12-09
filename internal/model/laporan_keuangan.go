package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type LaporanKeuangan struct {
	IDLaporan        uuid.UUID       `gorm:"type:uuid;default:gen_random_uuid();primaryKey" json:"id_laporan"`
	PeriodeBulan     time.Time       `gorm:"type:date;uniqueIndex;not null" json:"periode_bulan"`
	TotalPemasukan   decimal.Decimal `gorm:"type:decimal(15,2);not null" json:"total_pemasukan"`
	TotalPengeluaran decimal.Decimal `gorm:"type:decimal(15,2);not null" json:"total_pengeluaran"`
	TanggalDibuat    time.Time       `gorm:"type:date;not null;default:CURRENT_DATE" json:"tanggal_dibuat"`
}

func (l *LaporanKeuangan) BeforeCreate(tx *gorm.DB) (err error) {
	if l.IDLaporan == uuid.Nil {
		l.IDLaporan = uuid.New()
	}
	return nil
}
