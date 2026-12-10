package voucher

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

type VoucherUsecase interface {
	Create(ctx context.Context, req VoucherCreateRequest) (*model.Voucher, error)
	GetAll(ctx context.Context, onlyActive bool) ([]model.Voucher, error)
	GetByID(ctx context.Context, id uuid.UUID) (*model.Voucher, error)
	Validate(ctx context.Context, req VoucherValidateRequest) (*VoucherValidateResponse, error)
	Update(ctx context.Context, id uuid.UUID, req UpdateVoucherRequest) (*model.Voucher, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type voucherUsecase struct {
	repo VoucherRepository
}

func NewVoucherUsecase(repo VoucherRepository) VoucherUsecase {
	return &voucherUsecase{repo: repo}
}

func (u *voucherUsecase) Create(ctx context.Context, req VoucherCreateRequest) (*model.Voucher, error) {
	if req.NilaiDiskon.LessThanOrEqual(decimal.Zero) {
		return nil, sentinel.ErrInvalidDiscount
	}

	if !req.TanggalAkhir.After(req.TanggalMulai) {
		return nil, sentinel.ErrInvalidVoucherPeriod
	}

	normalizedKode := strings.ToUpper(strings.TrimSpace(req.Kode))
	existing, err := u.repo.FindUnexpiredByKode(ctx, normalizedKode, time.Now(), nil)
	if err != nil {
		slog.Error("gagal mengecek kode voucher", "error", err, "kode", normalizedKode)
		return nil, sentinel.ErrInternalServerError
	}
	if existing != nil {
		return nil, sentinel.ErrVoucherCodeIsUsed
	}

	voucher := &model.Voucher{
		Kode:         normalizedKode,
		NilaiDiskon:  req.NilaiDiskon,
		TanggalMulai: req.TanggalMulai,
		TanggalAkhir: req.TanggalAkhir,
	}

	if err := u.repo.Create(ctx, voucher); err != nil {
		slog.Error("gagal membuat voucher baru", "error", err, "kode", normalizedKode)
		return nil, sentinel.ErrInternalServerError
	}

	return voucher, nil
}

func (u *voucherUsecase) GetAll(ctx context.Context, onlyActive bool) ([]model.Voucher, error) {
	if onlyActive {
		list, err := u.repo.FindActive(ctx, time.Now())
		if err != nil {
			slog.Error("gagal mengambil daftar voucher aktif", "error", err)
			return nil, sentinel.ErrInternalServerError
		}
		return list, nil
	}

	list, err := u.repo.FindAll(ctx)
	if err != nil {
		slog.Error("gagal mengambil semua daftar voucher", "error", err)
		return nil, sentinel.ErrInternalServerError
	}
	return list, nil
}

func (u *voucherUsecase) GetByID(ctx context.Context, id uuid.UUID) (*model.Voucher, error) {
	voucher, err := u.repo.FindByID(ctx, id)
	if err != nil {
		slog.Error("gagal mengambil detail voucher", "error", err, "id_voucher", id)
		return nil, sentinel.ErrInternalServerError
	}
	if voucher == nil {
		return nil, sentinel.ErrVoucherNotFound
	}
	return voucher, nil
}

func (u *voucherUsecase) Validate(ctx context.Context, req VoucherValidateRequest) (*VoucherValidateResponse, error) {
	normalizedKode := strings.ToUpper(strings.TrimSpace(req.Kode))
	voucher, err := u.repo.FindByKode(ctx, normalizedKode)
	if err != nil {
		slog.Error("gagal memvalidasi voucher", "error", err, "kode", normalizedKode)
		return nil, sentinel.ErrInternalServerError
	}
	if voucher == nil {
		return nil, sentinel.ErrVoucherNotFound
	}

	now := time.Now()
	if now.Before(voucher.TanggalMulai) || now.After(voucher.TanggalAkhir) {
		return nil, sentinel.ErrInvalidVoucherPeriod
	}

	diskon := voucher.NilaiDiskon
	if req.TotalBelanja.LessThan(diskon) {
		diskon = req.TotalBelanja
	}

	return &VoucherValidateResponse{
		IDVoucher:   voucher.IDVoucher,
		Kode:        voucher.Kode,
		NilaiDiskon: diskon,
		Valid:       true,
	}, nil
}

func (u *voucherUsecase) Update(ctx context.Context, id uuid.UUID, req UpdateVoucherRequest) (*model.Voucher, error) {
	existing, err := u.repo.FindByID(ctx, id)
	if err != nil {
		slog.Error("gagal mengambil voucher sebelum update", "error", err, "id_voucher", id)
		return nil, sentinel.ErrInternalServerError
	}
	if existing == nil {
		return nil, sentinel.ErrVoucherNotFound
	}

	if req.NilaiDiskon != nil && req.NilaiDiskon.LessThanOrEqual(decimal.Zero) {
		return nil, sentinel.ErrInvalidDiscount
	}

	targetKode := existing.Kode
	if req.Kode != nil {
		normalizedKode := strings.ToUpper(strings.TrimSpace(*req.Kode))
		targetKode = normalizedKode
		if normalizedKode == existing.Kode {
			req.Kode = nil
		} else {
			req.Kode = &normalizedKode
		}
	}

	mulai := existing.TanggalMulai
	akhir := existing.TanggalAkhir
	if req.TanggalMulai != nil {
		mulai = *req.TanggalMulai
	}
	if req.TanggalAkhir != nil {
		akhir = *req.TanggalAkhir
	}
	if !akhir.After(mulai) {
		return nil, sentinel.ErrInvalidVoucherPeriod
	}

	now := time.Now()
	if !akhir.Before(now) {
		dup, err := u.repo.FindUnexpiredByKode(ctx, targetKode, now, &id)
		if err != nil {
			slog.Error("gagal mengecek duplikasi kode voucher saat update", "error", err, "kode", targetKode)
			return nil, sentinel.ErrInternalServerError
		}
		if dup != nil {
			return nil, sentinel.ErrVoucherCodeIsUsed
		}
	}

	if req.Kode == nil && req.NilaiDiskon == nil && req.TanggalMulai == nil && req.TanggalAkhir == nil {
		return existing, nil
	}

	if err := u.repo.Update(ctx, id, req); err != nil {
		slog.Error("gagal memperbarui voucher", "error", err, "id_voucher", id)
		return nil, err
	}

	updated, err := u.repo.FindByID(ctx, id)
	if err != nil {
		slog.Error("gagal mengambil voucher setelah update", "error", err, "id_voucher", id)
		return nil, sentinel.ErrInternalServerError
	}
	return updated, nil
}

func (u *voucherUsecase) Delete(ctx context.Context, id uuid.UUID) error {
	if err := u.repo.Delete(ctx, id); err != nil {
		slog.Error("gagal menghapus voucher", "error", err, "id_voucher", id)
		return err
	}
	return nil
}
