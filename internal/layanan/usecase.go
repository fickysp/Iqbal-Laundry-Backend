package layanan

import (
	"context"
	"log/slog"
	"strings"

	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/model"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/pkg/sentinel"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type LayananUsecase interface {
	Create(ctx context.Context, req LayananCreateRequest) (*model.Layanan, error)
	GetAll(ctx context.Context) ([]model.Layanan, error)
	GetByID(ctx context.Context, id uuid.UUID) (*model.Layanan, error)
	Update(ctx context.Context, id uuid.UUID, req UpdateLayananRequest) (*model.Layanan, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type layananUsecase struct {
	repo LayananRepository
}

func NewLayananUsecase(repo LayananRepository) LayananUsecase {
	return &layananUsecase{repo: repo}
}

func (u *layananUsecase) Create(ctx context.Context, req LayananCreateRequest) (*model.Layanan, error) {
	if req.Tarif.LessThanOrEqual(decimal.Zero) {
		return nil, sentinel.ErrInvalidTarif
	}

	jenisClean := strings.Join(strings.Fields(req.JenisLayanan), " ")
	existing, err := u.repo.FindByJenisLayanan(ctx, jenisClean)
	if err != nil {
		slog.Error("gagal mengecek duplikasi jenis layanan", "error", err, "jenis_layanan", jenisClean)
		return nil, sentinel.ErrInternalServerError
	}
	if existing != nil {
		return nil, sentinel.ErrLayananNameIsUsed
	}

	layanan := &model.Layanan{
		JenisLayanan: jenisClean,
		Tarif:        req.Tarif,
	}

	if err := u.repo.Create(ctx, layanan); err != nil {
		slog.Error("gagal membuat layanan baru", "error", err, "jenis_layanan", jenisClean)
		return nil, sentinel.ErrInternalServerError
	}

	return layanan, nil
}

func (u *layananUsecase) GetAll(ctx context.Context) ([]model.Layanan, error) {
	list, err := u.repo.FindAll(ctx)
	if err != nil {
		slog.Error("gagal mengambil daftar layanan", "error", err)
		return nil, sentinel.ErrInternalServerError
	}
	return list, nil
}

func (u *layananUsecase) GetByID(ctx context.Context, id uuid.UUID) (*model.Layanan, error) {
	layanan, err := u.repo.FindByID(ctx, id)
	if err != nil {
		slog.Error("gagal mengambil detail layanan", "error", err, "id_layanan", id)
		return nil, sentinel.ErrInternalServerError
	}
	if layanan == nil {
		return nil, sentinel.ErrLayananNotFound
	}
	return layanan, nil
}

func (u *layananUsecase) Update(ctx context.Context, id uuid.UUID, req UpdateLayananRequest) (*model.Layanan, error) {
	layanan, err := u.repo.FindByID(ctx, id)
	if err != nil {
		slog.Error("gagal mencari layanan sebelum update", "error", err, "id_layanan", id)
		return nil, sentinel.ErrInternalServerError
	}
	if layanan == nil {
		return nil, sentinel.ErrLayananNotFound
	}

	if req.Tarif != nil && req.Tarif.LessThanOrEqual(decimal.Zero) {
		return nil, sentinel.ErrInvalidTarif
	}

	if req.JenisLayanan != nil {
		jenisClean := strings.Join(strings.Fields(*req.JenisLayanan), " ")
		if strings.EqualFold(jenisClean, layanan.JenisLayanan) {
			if jenisClean == layanan.JenisLayanan {
				req.JenisLayanan = nil
			} else {
				req.JenisLayanan = &jenisClean
			}
		} else {
			existing, err := u.repo.FindByJenisLayanan(ctx, jenisClean)
			if err != nil {
				slog.Error("gagal mengecek duplikasi jenis layanan", "error", err, "jenis_layanan", jenisClean)
				return nil, sentinel.ErrInternalServerError
			}
			if existing != nil {
				return nil, sentinel.ErrLayananNameIsUsed
			}
			req.JenisLayanan = &jenisClean
		}
	}

	if req.JenisLayanan == nil && req.Tarif == nil {
		return layanan, nil
	}

	if err := u.repo.Update(ctx, id, req); err != nil {
		slog.Error("gagal memperbarui layanan", "error", err, "id_layanan", id)
		return nil, err
	}

	updated, err := u.repo.FindByID(ctx, id)
	if err != nil {
		slog.Error("gagal mengambil layanan setelah update", "error", err, "id_layanan", id)
		return nil, sentinel.ErrInternalServerError
	}
	return updated, nil
}

func (u *layananUsecase) Delete(ctx context.Context, id uuid.UUID) error {
	if err := u.repo.Delete(ctx, id); err != nil {
		slog.Error("gagal menghapus layanan", "error", err, "id_layanan", id)
		return err
	}
	return nil
}
