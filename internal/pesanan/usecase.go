package pesanan

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/model"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/pkg/midtrans"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/pkg/sentinel"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type PesananUsecase interface {
	CreatePesanan(ctx context.Context, userID *uuid.UUID, req CreatePesananRequest) (*PesananResponse, error)
	LacakPesanan(ctx context.Context, req LacakPesananRequest) (*LacakPesananResponse, error)
	GetByID(ctx context.Context, idPesanan uuid.UUID) (*PesananResponse, error)
	GetPesananSaya(ctx context.Context, userID uuid.UUID, status *model.StatusPesanan, page, limit int) ([]PesananResponse, int64, error)
	GetAllPesanan(ctx context.Context, status *model.StatusPesanan, page, limit int) ([]PesananResponse, int64, error)
	UpdateStatusAdmin(ctx context.Context, idPesanan uuid.UUID, req UpdateStatusPesananAdminRequest) (*PesananResponse, error)
}

type pesananUsecase struct {
	repo          PesananRepository
	paymentClient midtrans.Client
	frontendURL   string
}

func NewPesananUsecase(repo PesananRepository) PesananUsecase {
	return &pesananUsecase{repo: repo}
}

func NewPesananUsecaseWithPayment(repo PesananRepository, paymentClient midtrans.Client, frontendURL string) PesananUsecase {
	return &pesananUsecase{
		repo:          repo,
		paymentClient: paymentClient,
		frontendURL:   strings.TrimRight(strings.TrimSpace(frontendURL), "/"),
	}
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
		// Guest checkout: nama dan no_telp wajib ada, dibuat sebagai entri pelanggan tanpa id_user
		if req.NamaPemesan == nil || strings.TrimSpace(*req.NamaPemesan) == "" ||
			req.NoTelp == nil || strings.TrimSpace(*req.NoTelp) == "" {
			return nil, errors.New("nama_pemesan dan no_telp wajib diisi untuk pemesanan tamu")
		}
		cleanPhone := strings.TrimSpace(*req.NoTelp)
		cleanName := strings.TrimSpace(*req.NamaPemesan)

		pel = &model.Pelanggan{
			IDPelanggan: uuid.New(),
			UserID:      nil,
			NamaTamu:    &cleanName,
			NoTelp:      &cleanPhone,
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
		if err != nil {
			slog.Error("gagal mencari voucher pesanan", "error", err, "id_voucher", *req.IDVoucher)
			return nil, sentinel.ErrInternalServerError
		}
		if voucher == nil {
			return nil, sentinel.ErrVoucherNotFound
		}
		now := time.Now()
		if now.Before(voucher.TanggalMulai) || now.After(voucher.TanggalAkhir) {
			return nil, sentinel.ErrInvalidVoucherPeriod
		}
		diskon = voucher.NilaiDiskon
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

	u.tryInitMidtransSnap(ctx, pesanan, pel, layanan, transaksi, req.MetodePembayaran)

	return u.GetByID(ctx, pesananID)
}

func (u *pesananUsecase) tryInitMidtransSnap(
	ctx context.Context,
	pesanan *model.Pesanan,
	pel *model.Pelanggan,
	layanan *model.Layanan,
	transaksi *model.Transaksi,
	metode *string,
) {
	if u.paymentClient == nil || !u.paymentClient.IsConfigured() {
		return
	}
	if isCashPayment(metode) {
		return
	}
	grossAmount := transaksi.Nominal.Round(0).IntPart()
	if grossAmount <= 0 {
		return
	}

	orderID := "IL-" + pesanan.IDPesanan.String()
	customer := buildCustomerDetails(pel)
	var callbacks *midtrans.Callbacks
	if u.frontendURL != "" {
		callbacks = &midtrans.Callbacks{
			Finish: u.frontendURL + "/pesanan/" + pesanan.IDPesanan.String(),
		}
	}

	itemName := fmt.Sprintf("%s (%.2f kg)", layanan.JenisLayanan, *pesanan.Berat)
	snapReq := midtrans.SnapRequest{
		TransactionDetails: midtrans.TransactionDetails{
			OrderID:     orderID,
			GrossAmount: grossAmount,
		},
		ItemDetails: []midtrans.ItemDetail{
			{
				ID:       midtrans.TruncateField(layanan.IDLayanan.String(), 50),
				Price:    grossAmount,
				Quantity: 1,
				Name:     midtrans.TruncateField(itemName, 50),
			},
		},
		CustomerDetails: customer,
		Callbacks:       callbacks,
	}

	snapResp, err := u.paymentClient.CreateSnapTransaction(ctx, snapReq)
	if err != nil {
		slog.Warn("gagal membuat transaksi snap midtrans saat checkout, pesanan tetap tersimpan",
			"error", err,
			"id_pesanan", pesanan.IDPesanan,
			"id_transaksi", transaksi.IDTransaksi,
		)
		return
	}

	if err := u.repo.UpdateTransaksiSnap(ctx, transaksi.IDTransaksi, orderID, snapResp.Token, snapResp.RedirectURL); err != nil {
		slog.Warn("gagal menyimpan snap token ke database",
			"error", err,
			"id_transaksi", transaksi.IDTransaksi,
		)
	}
}

func isCashPayment(metode *string) bool {
	if metode == nil {
		return false
	}
	m := strings.ToLower(strings.TrimSpace(*metode))
	switch m {
	case "tunai", "cash", "tunai_counter", "cod":
		return true
	default:
		return false
	}
}

func buildCustomerDetails(pel *model.Pelanggan) *midtrans.CustomerDetails {
	if pel == nil {
		return nil
	}
	details := &midtrans.CustomerDetails{}
	if pel.User != nil {
		details.FirstName = midtrans.TruncateField(pel.User.NamaLengkap, 255)
		details.Email = midtrans.TruncateField(pel.User.Email, 255)
		details.Phone = midtrans.TruncateField(pel.User.NoTelp, 255)
	} else {
		if pel.NamaTamu != nil {
			details.FirstName = midtrans.TruncateField(*pel.NamaTamu, 255)
		}
		if pel.NoTelp != nil {
			details.Phone = midtrans.TruncateField(*pel.NoTelp, 255)
		}
	}
	if details.FirstName == "" && details.Email == "" && details.Phone == "" {
		return nil
	}
	return details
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

	// Validasi kepemilikan nomor telepon (user terdaftar atau tamu)
	noTelpPelanggan := ""
	namaPelanggan := "Pelanggan"
	if pesanan.Pelanggan.User != nil {
		noTelpPelanggan = pesanan.Pelanggan.User.NoTelp
		namaPelanggan = pesanan.Pelanggan.User.NamaLengkap
	} else {
		if pesanan.Pelanggan.NoTelp != nil {
			noTelpPelanggan = *pesanan.Pelanggan.NoTelp
		}
		if pesanan.Pelanggan.NamaTamu != nil && strings.TrimSpace(*pesanan.Pelanggan.NamaTamu) != "" {
			namaPelanggan = *pesanan.Pelanggan.NamaTamu
		}
	}

	cleanStoredPhone := normalizePhone(noTelpPelanggan)
	cleanReqPhone := normalizePhone(req.NoTelp)
	if cleanStoredPhone == "" || cleanReqPhone == "" || cleanStoredPhone != cleanReqPhone {
		return nil, sentinel.ErrPesananNotFound
	}

	statusBayar := "pending"
	if trx != nil {
		statusBayar = string(trx.StatusPembayaran)
	}

	riwayat := buildStatusSteps(pesanan.StatusPesanan, pesanan.CreatedAt, pesanan.TanggalSelesai, pesanan.BuktiPengiriman)

	return &LacakPesananResponse{
		IDPesanan:               pesanan.IDPesanan,
		StatusPesanan:           pesanan.StatusPesanan,
		NamaPelangganDisamarkan: maskName(namaPelanggan),
		NoTelpDisamarkan:        maskPhone(strings.TrimSpace(noTelpPelanggan)),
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

func (u *pesananUsecase) GetPesananSaya(ctx context.Context, userID uuid.UUID, status *model.StatusPesanan, page, limit int) ([]PesananResponse, int64, error) {
	list, total, err := u.repo.FindByUser(ctx, userID, status, page, limit)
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
	existing, _, err := u.repo.FindByID(ctx, idPesanan)
	if err != nil {
		slog.Error("gagal mencari pesanan sebelum update status admin", "error", err, "id_pesanan", idPesanan)
		return nil, sentinel.ErrInternalServerError
	}
	if existing == nil {
		return nil, sentinel.ErrPesananNotFound
	}

	if err := validateAdminTransition(existing.StatusPesanan, req.StatusPesanan); err != nil {
		return nil, err
	}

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
		IDKurirJemput:  p.IDKurirJemput,
		IDKurirAntar:   p.IDKurirAntar,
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

var mainOrderFlow = []model.StatusPesanan{
	model.StatusMenungguPenjemputan,
	model.StatusDijemput,
	model.StatusDiterima,
	model.StatusDiproses,
	model.StatusSiapDiantar,
	model.StatusSedangDiantar,
	model.StatusSelesai,
}

func validateAdminTransition(current, target model.StatusPesanan) error {
	if current == target {
		return nil
	}

	if current == model.StatusSelesai || current == model.StatusDibatalkan {
		return sentinel.ErrInvalidStatusOrder
	}

	if current == model.StatusMenungguPembayaranBatal {
		if target == model.StatusDibatalkan {
			return nil
		}
		return sentinel.ErrInvalidStatusOrder
	}

	if target == model.StatusMenungguPembayaranBatal || target == model.StatusDibatalkan {
		return nil
	}

	currIdx := statusFlowIndex(current)
	targetIdx := statusFlowIndex(target)
	if currIdx == -1 || targetIdx == -1 || targetIdx <= currIdx {
		return sentinel.ErrInvalidStatusOrder
	}

	return nil
}

func statusFlowIndex(s model.StatusPesanan) int {
	for idx, item := range mainOrderFlow {
		if item == s {
			return idx
		}
	}
	return -1
}

func buildStatusSteps(current model.StatusPesanan, createdAt time.Time, selesaiAt *time.Time, bukti []model.BuktiPengiriman) []StatusStep {
	currentIndex := statusFlowIndex(current)

	var dijemputAt *time.Time
	var antarSelesaiAt *time.Time
	for i := range bukti {
		b := &bukti[i]
		if b.Tipe == model.TipePenjemputan && dijemputAt == nil {
			t := b.WaktuSerah
			dijemputAt = &t
		}
		if b.Tipe == model.TipePengantaran && antarSelesaiAt == nil {
			t := b.WaktuSerah
			antarSelesaiAt = &t
		}
	}

	steps := make([]StatusStep, 0, len(mainOrderFlow))
	for idx, s := range mainOrderFlow {
		isDone := currentIndex >= idx
		var t *time.Time
		if idx == 0 {
			t = &createdAt
		} else if s == model.StatusDijemput && isDone && dijemputAt != nil {
			t = dijemputAt
		} else if s == model.StatusSelesai && isDone {
			if selesaiAt != nil {
				t = selesaiAt
			} else if antarSelesaiAt != nil {
				t = antarSelesaiAt
			}
		}

		steps = append(steps, StatusStep{
			Status:  s,
			Waktu:   t,
			Selesai: isDone,
		})
	}
	return steps
}

func normalizePhone(phone string) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(phone) {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	digits := b.String()
	if strings.HasPrefix(digits, "62") && len(digits) > 2 {
		digits = "0" + digits[2:]
	}
	return digits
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
	if len(phone) <= 4 {
		return phone
	}
	if len(phone) <= 8 {
		return phone[:2] + strings.Repeat("*", len(phone)-4) + phone[len(phone)-2:]
	}
	return phone[:4] + strings.Repeat("*", len(phone)-8) + phone[len(phone)-4:]
}
