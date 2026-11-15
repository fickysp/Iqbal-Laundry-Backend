package layanan

import (
	"context"
	"errors"

	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/model"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/pkg/sentinel"
	"github.com/patrickmn/go-cache"
)

const cacheKeyAllLayanan = "layanan:all"

type layananUsecase struct {
	repo  LayananRepo
	cache *cache.Cache
}

type LayananUsecase interface {
	Create(ctx context.Context, req LayananCreateRequest) error
}

func NewLayananUsecase(repo LayananRepo, c *cache.Cache) LayananUsecase {
	return &layananUsecase{
		repo:  repo,
		cache: c,
	}
}

func (u *layananUsecase) Create(ctx context.Context, req LayananCreateRequest) error {
	layanan := &model.Layanan{
		JenisLayanan: req.JenisLayanan,
		Tarif:        req.Tarif,
	}
	if err := u.repo.Create(ctx, layanan); err != nil {
		return err
	}
	u.cache.Delete(cacheKeyAllLayanan)
	return nil
}

func (u *layananUsecase) GetLayananById(ctx context.Context, id string) (*LayananResponse, error) {
	resp, err := u.repo.GetById(ctx, id)
	if resp == nil && err != nil {
		return &LayananResponse{}, sentinel.ErrInternalServerError
	} else if resp == nil && err == nil {
		return &LayananResponse{}, errors.New("Layanan tidak ditemukan")
	}

	return &LayananResponse{
		IDLayanan:    resp.IDLayanan.String(),
		JenisLayanan: resp.JenisLayanan,
		Tarif:        resp.Tarif,
	}, nil
}

func (u *layananUsecase) GetAllLayanan(ctx context.Context) ([]LayananResponse, error) {
	if cached, found := u.cache.Get(cacheKeyAllLayanan); found {
		return cached.([]LayananResponse), nil
	}

	resp, err := u.repo.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	var data []LayananResponse
	for _, lay := range resp {
		data = append(data, LayananResponse{
			IDLayanan:    lay.IDLayanan.String(),
			JenisLayanan: lay.JenisLayanan,
			Tarif:        lay.Tarif,
		})
	}

	u.cache.Set(cacheKeyAllLayanan, data, cache.DefaultExpiration)
	return data, nil
}
