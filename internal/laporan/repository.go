package laporan

import (
	"context"
	"time"

	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/model"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

type LaporanRepository interface {
	GetLaporanBulanan(ctx context.Context, startOfMonth, endOfMonth time.Time) (*LaporanKeuanganResponse, error)
	GetDashboardKPI(ctx context.Context, todayStart, todayEnd, monthStart, monthEnd time.Time) (*DashboardKPIResponse, error)
}

type laporanRepository struct {
	db *gorm.DB
}

func NewLaporanRepository(db *gorm.DB) LaporanRepository {
	return &laporanRepository{db: db}
}

func (r *laporanRepository) GetLaporanBulanan(ctx context.Context, startOfMonth, endOfMonth time.Time) (*LaporanKeuanganResponse, error) {
	type SumResult struct {
		Total decimal.Decimal
	}
	var sumPemasukan SumResult
	err := r.db.WithContext(ctx).
		Model(&model.Transaksi{}).
		Select("COALESCE(SUM(nominal), 0) as total").
		Where("status_pembayaran IN ? AND updated_at >= ? AND updated_at < ?",
			[]model.StatusPembayaran{model.PembayaranSettlement, model.PembayaranSuccess},
			startOfMonth, endOfMonth,
		).
		Scan(&sumPemasukan).Error
	if err != nil {
		return nil, err
	}

	var sumPengeluaran SumResult
	err = r.db.WithContext(ctx).
		Model(&model.Pengeluaran{}).
		Select("COALESCE(SUM(nominal), 0) as total").
		Where("tanggal >= ? AND tanggal < ?", startOfMonth, endOfMonth).
		Scan(&sumPengeluaran).Error
	if err != nil {
		return nil, err
	}

	var countPesananSelesai int64
	err = r.db.WithContext(ctx).
		Model(&model.Pesanan{}).
		Where("status_pesanan = ? AND updated_at >= ? AND updated_at < ?",
			model.StatusSelesai, startOfMonth, endOfMonth,
		).
		Count(&countPesananSelesai).Error
	if err != nil {
		return nil, err
	}

	labaBersih := sumPemasukan.Total.Sub(sumPengeluaran.Total)

	return &LaporanKeuanganResponse{
		PeriodeBulan:        startOfMonth.Format("2006-01-02"),
		TotalPemasukan:      sumPemasukan.Total,
		TotalPengeluaran:    sumPengeluaran.Total,
		LabaBersih:          labaBersih,
		TotalPesananSelesai: countPesananSelesai,
		TanggalDibuat:       time.Now().Format("2006-01-02"),
	}, nil
}

func (r *laporanRepository) GetDashboardKPI(ctx context.Context, todayStart, todayEnd, monthStart, monthEnd time.Time) (*DashboardKPIResponse, error) {
	var pesananHariIni int64
	_ = r.db.WithContext(ctx).
		Model(&model.Pesanan{}).
		Where("created_at >= ? AND created_at < ?", todayStart, todayEnd).
		Count(&pesananHariIni).Error

	var pesananAktif int64
	_ = r.db.WithContext(ctx).
		Model(&model.Pesanan{}).
		Where("status_pesanan NOT IN ?", []model.StatusPesanan{model.StatusSelesai, model.StatusDibatalkan}).
		Count(&pesananAktif).Error

	var kurirAktif int64
	_ = r.db.WithContext(ctx).
		Model(&model.User{}).
		Where("role = ? AND is_active = ?", model.KurirRole, true).
		Count(&kurirAktif).Error

	type SumResult struct {
		Total decimal.Decimal
	}
	var sumBulanIni SumResult
	_ = r.db.WithContext(ctx).
		Model(&model.Transaksi{}).
		Select("COALESCE(SUM(nominal), 0) as total").
		Where("status_pembayaran IN ? AND updated_at >= ? AND updated_at < ?",
			[]model.StatusPembayaran{model.PembayaranSettlement, model.PembayaranSuccess},
			monthStart, monthEnd,
		).
		Scan(&sumBulanIni).Error

	return &DashboardKPIResponse{
		PesananHariIni:     pesananHariIni,
		PesananAktifCount:  pesananAktif,
		KurirAktifCount:    kurirAktif,
		PendapatanBulanIni: sumBulanIni.Total,
	}, nil
}
