package laporan

import (
	"context"
	"log/slog"
	"time"

	"github.com/fickysp/Iqbal-Laundry-Backend.git/pkg/sentinel"
)

type LaporanUsecase interface {
	GetLaporanBulanan(ctx context.Context, periodeStr string) (*LaporanKeuanganResponse, error)
	GetDashboardKPI(ctx context.Context) (*DashboardKPIResponse, error)
}

type laporanUsecase struct {
	repo LaporanRepository
}

func NewLaporanUsecase(repo LaporanRepository) LaporanUsecase {
	return &laporanUsecase{repo: repo}
}

func (u *laporanUsecase) GetLaporanBulanan(ctx context.Context, periodeStr string) (*LaporanKeuanganResponse, error) {
	now := time.Now()
	targetDate := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())

	if periodeStr != "" {
		parsed, err := time.Parse("2006-01", periodeStr)
		if err == nil {
			targetDate = time.Date(parsed.Year(), parsed.Month(), 1, 0, 0, 0, 0, now.Location())
		}
	}

	startOfMonth := targetDate
	endOfMonth := startOfMonth.AddDate(0, 1, 0)

	res, err := u.repo.GetLaporanBulanan(ctx, startOfMonth, endOfMonth)
	if err != nil {
		slog.Error("gagal mengambil laporan bulanan", "error", err)
		return nil, sentinel.ErrInternalServerError
	}

	return res, nil
}

func (u *laporanUsecase) GetDashboardKPI(ctx context.Context) (*DashboardKPIResponse, error) {
	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	todayEnd := todayStart.Add(24 * time.Hour)

	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	monthEnd := monthStart.AddDate(0, 1, 0)

	res, err := u.repo.GetDashboardKPI(ctx, todayStart, todayEnd, monthStart, monthEnd)
	if err != nil {
		slog.Error("gagal mengambil dashboard kpi", "error", err)
		return nil, sentinel.ErrInternalServerError
	}

	return res, nil
}
