package pengeluaran

import (
	"context"
	"log/slog"
	"strings"
	"time"

	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/model"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/pkg/sentinel"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type PengeluaranUsecase interface {
	Create(ctx context.Context, req CreatePengeluaranRequest) (*model.Pengeluaran, error)
	GetAll(ctx context.Context, kategori model.KategoriPengeluaran, startDate, endDate *time.Time, page, limit int) ([]model.Pengeluaran, int64, error)
	GetByID(ctx context.Context, id uuid.UUID) (*model.Pengeluaran, error)
	Update(ctx context.Context, id uuid.UUID, req UpdatePengeluaranRequest) (*model.Pengeluaran, error)
	Delete(ctx context.Context, id uuid.UUID) error
	GetRingkasanLogistikBulanan(ctx context.Context, year int, month time.Month) (*RingkasanLogistikBulananResponse, error)
}

type pengeluaranUsecase struct {
	repo PengeluaranRepository
}

func NewPengeluaranUsecase(repo PengeluaranRepository) PengeluaranUsecase {
	return &pengeluaranUsecase{repo: repo}
}

func (u *pengeluaranUsecase) Create(ctx context.Context, req CreatePengeluaranRequest) (*model.Pengeluaran, error) {
	if req.Nominal.LessThanOrEqual(decimal.Zero) {
		return nil, sentinel.ErrInvalidNominal
	}

	tanggal := time.Now()
	if req.Tanggal != nil {
		tanggal = *req.Tanggal
	}

	pengeluaran := &model.Pengeluaran{
		IDPengeluaran: uuid.New(),
		Kategori:      model.KategoriPengeluaran(strings.ToLower(strings.TrimSpace(string(req.Kategori)))),
		Deskripsi:     strings.TrimSpace(req.Deskripsi),
		Nominal:       req.Nominal,
		Tanggal:       tanggal,
	}

	if err := u.repo.Create(ctx, pengeluaran); err != nil {
		slog.Error("gagal mencatat pengeluaran baru", "error", err, "kategori", pengeluaran.Kategori)
		return nil, sentinel.ErrInternalServerError
	}

	return pengeluaran, nil
}

func (u *pengeluaranUsecase) GetAll(ctx context.Context, kategori model.KategoriPengeluaran, startDate, endDate *time.Time, page, limit int) ([]model.Pengeluaran, int64, error) {
	if startDate != nil && endDate != nil && endDate.Before(*startDate) {
		return nil, 0, sentinel.ErrInvalidDateRange
	}

	cleanKategori := model.KategoriPengeluaran(strings.ToLower(strings.TrimSpace(string(kategori))))

	list, total, err := u.repo.FindAll(ctx, cleanKategori, startDate, endDate, page, limit)
	if err != nil {
		slog.Error("gagal mengambil daftar pengeluaran", "error", err)
		return nil, 0, sentinel.ErrInternalServerError
	}
	return list, total, nil
}

func (u *pengeluaranUsecase) GetByID(ctx context.Context, id uuid.UUID) (*model.Pengeluaran, error) {
	pengeluaran, err := u.repo.FindByID(ctx, id)
	if err != nil {
		slog.Error("gagal mengambil detail pengeluaran", "error", err, "id_pengeluaran", id)
		return nil, sentinel.ErrInternalServerError
	}
	if pengeluaran == nil {
		return nil, sentinel.ErrPengeluaranNotFound
	}
	return pengeluaran, nil
}

func (u *pengeluaranUsecase) Update(ctx context.Context, id uuid.UUID, req UpdatePengeluaranRequest) (*model.Pengeluaran, error) {
	existing, err := u.repo.FindByID(ctx, id)
	if err != nil {
		slog.Error("gagal mencari data pengeluaran sebelum update", "error", err, "id_pengeluaran", id)
		return nil, sentinel.ErrInternalServerError
	}
	if existing == nil {
		return nil, sentinel.ErrPengeluaranNotFound
	}

	if req.Nominal != nil && req.Nominal.LessThanOrEqual(decimal.Zero) {
		return nil, sentinel.ErrInvalidNominal
	}

	if req.Kategori != nil {
		cleanKat := model.KategoriPengeluaran(strings.ToLower(strings.TrimSpace(string(*req.Kategori))))
		req.Kategori = &cleanKat
	}

	if req.Deskripsi != nil {
		cleanDesc := strings.TrimSpace(*req.Deskripsi)
		req.Deskripsi = &cleanDesc
	}

	if req.Kategori == nil && req.Deskripsi == nil && req.Nominal == nil && req.Tanggal == nil {
		return existing, nil
	}

	if err := u.repo.Update(ctx, id, req); err != nil {
		slog.Error("gagal memperbarui data pengeluaran", "error", err, "id_pengeluaran", id)
		return nil, err
	}

	updated, err := u.repo.FindByID(ctx, id)
	if err != nil {
		slog.Error("gagal mengambil data pengeluaran setelah update", "error", err, "id_pengeluaran", id)
		return nil, sentinel.ErrInternalServerError
	}
	return updated, nil
}

func (u *pengeluaranUsecase) Delete(ctx context.Context, id uuid.UUID) error {
	if err := u.repo.Delete(ctx, id); err != nil {
		slog.Error("gagal menghapus data pengeluaran", "error", err, "id_pengeluaran", id)
		return err
	}
	return nil
}

func (u *pengeluaranUsecase) GetRingkasanLogistikBulanan(ctx context.Context, year int, month time.Month) (*RingkasanLogistikBulananResponse, error) {
	startOfMonth := time.Date(year, month, 1, 0, 0, 0, 0, time.Local)
	endOfMonth := startOfMonth.AddDate(0, 1, 0)

	totalBensin, err := u.repo.SumNominalByKategoriAndRange(ctx, []model.KategoriPengeluaran{model.KategoriBensinKurir}, startOfMonth, endOfMonth)
	if err != nil {
		slog.Error("gagal menghitung total biaya bensin bulanan", "error", err, "periode", startOfMonth.Format("2006-01"))
		return nil, sentinel.ErrInternalServerError
	}

	totalTenaga, err := u.repo.SumNominalByKategoriAndRange(ctx, []model.KategoriPengeluaran{model.KategoriTenagaKurir}, startOfMonth, endOfMonth)
	if err != nil {
		slog.Error("gagal menghitung total biaya tenaga kurir bulanan", "error", err, "periode", startOfMonth.Format("2006-01"))
		return nil, sentinel.ErrInternalServerError
	}

	return &RingkasanLogistikBulananResponse{
		Bulan:                 startOfMonth.Format("2006-01"),
		TotalBiayaBensin:      totalBensin,
		TotalBiayaTenagaKurir: totalTenaga,
		TotalBiayaLogistik:    totalBensin.Add(totalTenaga),
	}, nil
}
