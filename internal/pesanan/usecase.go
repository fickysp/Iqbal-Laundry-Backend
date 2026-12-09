package pesanan

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/model"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/pkg/sentinel"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type PesananUsecase interface {
	CreatePesanan(ctx context.Context, userID *uuid.UUID, req CreatePesananRequest) (*PesananResponse, error)
	LacakPesanan(ctx context.Context, req LacakPesananRequest) (*LacakPesananResponse, error)
	GetByID(ctx context.Context, idPesanan uuid.UUID) (*PesananResponse, error)
	GetPesananSaya(ctx context.Context, userID uuid.UUID, page, limit int) ([]PesananResponse, int64, error)
	GetAllPesanan(ctx context.Context, status *model.StatusPesanan, page, limit int) ([]PesananResponse, int64, error)
	UpdateStatusAdmin(ctx context.Context, idPesanan uuid.UUID, req UpdateStatusPesananAdminRequest) (*PesananResponse, error)
}

type pesananUsecase struct {
	repo PesananRepository
}

func NewPesananUsecase(repo PesananRepository) PesananUsecase {
	return &pesananUsecase{repo: repo}
}

func (u *pesananUsecase) CreatePesanan(ctx context.Context, userID *uuid.UUID, req CreatePesananRequest) (*PesananResponse, error) {
	layanan, err := u.repo.FindLayananByID(ctx, req.IDLayanan)
	if err != nil {
		slog.Error("gagal mencari layanan untuk pesanan", "error", err, "id_layanan", req.IDLayanan)
		return nil, sentinel.ErrInternalServerError
	}
	if layanan == nil {
		return nil, sentinel.ErrLayananNotFound
	}

	var pel *model.Pelanggan
	if userID != nil {
		existingPel, err := u.repo.FindPelangganByUserID(ctx, *userID)
		if err != nil {
			slog.Error("gagal mencari profil pelanggan", "error", err, "user_id", *userID)
			return nil, sentinel.ErrInternalServerError
		}
		if existingPel != nil {
			pel = existingPel
		} else {
			pel = &model.Pelanggan{
				IDPelanggan: uuid.New(),
				UserID:      userID,
				Alamat:      &req.AlamatJemput,
				Latitude:    req.Latitude,
				Longitude:   req.Longitude,
			}
		}
	} else {
		// Guest checkout: nama dan no_telp wajib ada
		if req.NamaPemesan == nil || strings.TrimSpace(*req.NamaPemesan) == "" ||
			req.NoTelp == nil || strings.TrimSpace(*req.NoTelp) == "" {
			return nil, errors.New("nama_pemesan dan no_telp wajib diisi untuk pemesanan tamu")
		}
		cleanPhone := strings.TrimSpace(*req.NoTelp)
		cleanName := strings.TrimSpace(*req.NamaPemesan)
		dummyEmail := "guest_" + uuid.New().String()[:8] + "@iqballaundry.local"

		dummyUser := &model.User{
			IDUser:      uuid.New(),
			NamaLengkap: cleanName,
			Email:       dummyEmail,
			NoTelp:      cleanPhone,
			Password:    uuid.New().String(), // dummy non-login password
			Role:        model.UserRole,
			IsActive:    true,
		}

		pel = &model.Pelanggan{
			IDPelanggan: uuid.New(),
			UserID:      &dummyUser.IDUser,
			User:        dummyUser,
			Alamat:      &req.AlamatJemput,
			Latitude:    req.Latitude,
			Longitude:   req.Longitude,
		}
	}

	// Kalkulasi Biaya
	berat := 1.0
	if req.BeratPerkiraan != nil && *req.BeratPerkiraan > 0 {
		berat = *req.BeratPerkiraan
	}
	hargaLayanan := layanan.Tarif.Mul(decimal.NewFromFloat(berat))

	// Biaya logistik: dasar Rp 5.000 + Rp 2.000/km jika jarak > 1 km
	biayaLogistik := decimal.NewFromInt(5000)
	if req.JarakKm != nil && *req.JarakKm > 1.0 {
		tambahan := decimal.NewFromFloat((*req.JarakKm - 1.0) * 2000)
		biayaLogistik = biayaLogistik.Add(tambahan)
	}

	diskon := decimal.Zero
	if req.IDVoucher != nil {
		voucher, err := u.repo.FindVoucherByID(ctx, *req.IDVoucher)
		if err == nil && voucher != nil {
			now := time.Now()
			if now.After(voucher.TanggalMulai) && now.Before(voucher.TanggalAkhir) {
				diskon = voucher.NilaiDiskon
			}
		}
	}

	total := hargaLayanan.Add(biayaLogistik).Sub(diskon)
	if total.LessThan(decimal.Zero) {
		total = decimal.Zero
	}

	pesananID := uuid.New()
	pesanan := &model.Pesanan{
		IDPesanan:      pesananID,
		IDPelanggan:    pel.IDPelanggan,
		IDLayanan:      req.IDLayanan,
		IDVoucher:      req.IDVoucher,
		JenisCucian:    req.JenisCucian,
		Berat:          &berat,
		BiayaLogistik:  biayaLogistik,
		TotalHarga:     &total,
		StatusPesanan:  model.StatusMenungguPenjemputan,
		AlamatJemput:   req.AlamatJemput,
		Latitude:       req.Latitude,
		Longitude:      req.Longitude,
		JarakKm:        req.JarakKm,
	}

	transaksi := &model.Transaksi{
		IDTransaksi:      uuid.New(),
		IDPesanan:        pesananID,
		Nominal:          total,
		MetodePembayaran: req.MetodePembayaran,
		StatusPembayaran: model.PembayaranPending,
	}

	if err := u.repo.CreatePesananTx(ctx, pesanan, pel, transaksi); err != nil {
		slog.Error("gagal menyimpan pesanan baru", "error", err)
		return nil, sentinel.ErrInternalServerError
	}

	return u.GetByID(ctx, pesananID)
}

func (u *pesananUsecase) LacakPesanan(ctx context.Context, req LacakPesananRequest) (*LacakPesananResponse, error) {
	pesanan, trx, err := u.repo.FindLacak(ctx, req.IDPesanan)
	if err != nil {
		slog.Error("gagal melacak pesanan", "error", err, "id_pesanan", req.IDPesanan)
		return nil, sentinel.ErrInternalServerError
	}
	if pesanan == nil {
		return nil, sentinel.ErrPesananNotFound
	}

	// Validasi kepemilikan nomor telepon
	noTelpPelanggan := ""
	namaPelanggan := "Pelanggan"
	if pesanan.Pelanggan.User != nil {
		noTelpPelanggan = pesanan.Pelanggan.User.NoTelp
		namaPelanggan = pesanan.Pelanggan.User.NamaLengkap
	}

	cleanReqPhone := strings.TrimSpace(req.NoTelp)
	if !strings.HasSuffix(noTelpPelanggan, cleanReqPhone) && !strings.HasSuffix(cleanReqPhone, noTelpPelanggan) {
		return nil, sentinel.ErrPesananNotFound
	}

	statusBayar := "pending"
	if trx != nil {
		statusBayar = string(trx.StatusPembayaran)
	}

	riwayat := buildStatusSteps(pesanan.StatusPesanan, pesanan.CreatedAt, pesanan.TanggalSelesai)

	return &LacakPesananResponse{
		IDPesanan:               pesanan.IDPesanan,
		StatusPesanan:           pesanan.StatusPesanan,
		NamaPelangganDisamarkan: maskName(namaPelanggan),
		NoTelpDisamarkan:        maskPhone(noTelpPelanggan),
		JenisCucian:             pesanan.JenisCucian,
		Berat:                   pesanan.Berat,
		TotalHarga:              pesanan.TotalHarga,
		StatusPembayaran:        statusBayar,
		RiwayatStatus:           riwayat,
	}, nil
}

func (u *pesananUsecase) GetByID(ctx context.Context, idPesanan uuid.UUID) (*PesananResponse, error) {
	p, trx, err := u.repo.FindByID(ctx, idPesanan)
	if err != nil {
		slog.Error("gagal mengambil detail pesanan", "error", err, "id_pesanan", idPesanan)
		return nil, sentinel.ErrInternalServerError
	}
	if p == nil {
		return nil, sentinel.ErrPesananNotFound
	}

	return toPesananResponse(p, trx), nil
}

func (u *pesananUsecase) GetPesananSaya(ctx context.Context, userID uuid.UUID, page, limit int) ([]PesananResponse, int64, error) {
	list, total, err := u.repo.FindByUser(ctx, userID, page, limit)
	if err != nil {
		slog.Error("gagal mengambil riwayat pesanan pelanggan", "error", err, "user_id", userID)
		return nil, 0, sentinel.ErrInternalServerError
	}

	responses := make([]PesananResponse, 0, len(list))
	for _, p := range list {
		responses = append(responses, *toPesananResponse(&p, nil))
	}
	return responses, total, nil
}

func (u *pesananUsecase) GetAllPesanan(ctx context.Context, status *model.StatusPesanan, page, limit int) ([]PesananResponse, int64, error) {
	list, total, err := u.repo.FindAll(ctx, status, page, limit)
	if err != nil {
		slog.Error("gagal mengambil daftar semua pesanan untuk admin", "error", err)
		return nil, 0, sentinel.ErrInternalServerError
	}

	responses := make([]PesananResponse, 0, len(list))
	for _, p := range list {
		responses = append(responses, *toPesananResponse(&p, nil))
	}
	return responses, total, nil
}

func (u *pesananUsecase) UpdateStatusAdmin(ctx context.Context, idPesanan uuid.UUID, req UpdateStatusPesananAdminRequest) (*PesananResponse, error) {
	if err := u.repo.UpdateStatusAdmin(ctx, idPesanan, req.StatusPesanan, req.IDKurirJemput, req.IDKurirAntar); err != nil {
		slog.Error("gagal memperbarui status pesanan oleh admin", "error", err, "id_pesanan", idPesanan)
		return nil, err
	}
	return u.GetByID(ctx, idPesanan)
}

func toPesananResponse(p *model.Pesanan, trx *model.Transaksi) *PesananResponse {
	var layRes *LayananBriefResponse
	if p.Layanan.IDLayanan != uuid.Nil {
		layRes = &LayananBriefResponse{
			IDLayanan:    p.Layanan.IDLayanan,
			JenisLayanan: p.Layanan.JenisLayanan,
			Tarif:        p.Layanan.Tarif,
		}
	}

	var kjRes *KurirBriefResponse
	if p.KurirJemput != nil {
		kjRes = &KurirBriefResponse{
			IDUser:      p.KurirJemput.IDUser,
			NamaLengkap: p.KurirJemput.NamaLengkap,
			NoTelp:      p.KurirJemput.NoTelp,
		}
	}

	var kaRes *KurirBriefResponse
	if p.KurirAntar != nil {
		kaRes = &KurirBriefResponse{
			IDUser:      p.KurirAntar.IDUser,
			NamaLengkap: p.KurirAntar.NamaLengkap,
			NoTelp:      p.KurirAntar.NoTelp,
		}
	}

	var trxRes *TransaksiBriefResponse
	if trx != nil {
		trxRes = &TransaksiBriefResponse{
			IDTransaksi:      trx.IDTransaksi,
			Nominal:          trx.Nominal,
			MetodePembayaran: trx.MetodePembayaran,
			StatusPembayaran: trx.StatusPembayaran,
			SnapToken:        trx.SnapToken,
			SnapURL:          trx.SnapURL,
		}
	}

	return &PesananResponse{
		IDPesanan:      p.IDPesanan,
		StatusPesanan:  p.StatusPesanan,
		JenisCucian:    p.JenisCucian,
		Berat:          p.Berat,
		BiayaLogistik:  p.BiayaLogistik,
		TotalHarga:     p.TotalHarga,
		AlamatJemput:   p.AlamatJemput,
		Latitude:       p.Latitude,
		Longitude:      p.Longitude,
		JarakKm:        p.JarakKm,
		TanggalSelesai: p.TanggalSelesai,
		CreatedAt:      p.CreatedAt,
		UpdatedAt:      p.UpdatedAt,
		Layanan:        layRes,
		KurirJemput:    kjRes,
		KurirAntar:     kaRes,
		Transaksi:      trxRes,
	}
}

func buildStatusSteps(current model.StatusPesanan, createdAt time.Time, selesaiAt *time.Time) []StatusStep {
	canonicalFlow := []model.StatusPesanan{
		model.StatusMenungguPenjemputan,
		model.StatusDijemput,
		model.StatusDiterima,
		model.StatusDiproses,
		model.StatusSiapDiantar,
		model.StatusSedangDiantar,
		model.StatusSelesai,
	}

	currentIndex := -1
	for idx, s := range canonicalFlow {
		if s == current {
			currentIndex = idx
			break
		}
	}

	steps := make([]StatusStep, 0, len(canonicalFlow))
	for idx, s := range canonicalFlow {
		isDone := currentIndex >= idx
		var t *time.Time
		if idx == 0 {
			t = &createdAt
		} else if s == model.StatusSelesai && isDone && selesaiAt != nil {
			t = selesaiAt
		}

		steps = append(steps, StatusStep{
			Status:  s,
			Waktu:   t,
			Selesai: isDone,
		})
	}
	return steps
}

func maskName(name string) string {
	parts := strings.Split(strings.TrimSpace(name), " ")
	for i, p := range parts {
		if len(p) <= 2 {
			continue
		}
		parts[i] = p[:2] + strings.Repeat("*", len(p)-2)
	}
	return strings.Join(parts, " ")
}

func maskPhone(phone string) string {
	phone = strings.TrimSpace(phone)
	if len(phone) <= 6 {
		return phone
	}
	return phone[:4] + strings.Repeat("*", len(phone)-8) + phone[len(phone)-4:]
}
