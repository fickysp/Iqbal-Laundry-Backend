package pesanan

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/model"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/pkg/midtrans"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/pkg/sentinel"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type mockPesananRepo struct {
	layanan   *model.Layanan
	pelanggan *model.Pelanggan
	pesanan   *model.Pesanan
	trx       *model.Transaksi
	created   struct {
		pesanan   *model.Pesanan
		pelanggan *model.Pelanggan
		trx       *model.Transaksi
	}
}

func (m *mockPesananRepo) CreatePesananTx(ctx context.Context, pesanan *model.Pesanan, pelanggan *model.Pelanggan, transaksi *model.Transaksi) error {
	m.created.pesanan = pesanan
	m.created.pelanggan = pelanggan
	m.created.trx = transaksi
	pesanan.Layanan = *m.layanan
	m.pesanan = pesanan
	m.pelanggan = pelanggan
	m.trx = transaksi
	return nil
}

func (m *mockPesananRepo) FindByID(ctx context.Context, id uuid.UUID) (*model.Pesanan, *model.Transaksi, error) {
	if m.pesanan != nil && m.pesanan.IDPesanan == id {
		return m.pesanan, m.trx, nil
	}
	return nil, nil, nil
}

func (m *mockPesananRepo) FindByUser(ctx context.Context, userID uuid.UUID, status *model.StatusPesanan, page, limit int) ([]model.Pesanan, int64, error) {
	return []model.Pesanan{}, 0, nil
}

func (m *mockPesananRepo) FindAll(ctx context.Context, status *model.StatusPesanan, page, limit int) ([]model.Pesanan, int64, error) {
	return []model.Pesanan{}, 0, nil
}

func (m *mockPesananRepo) FindLacak(ctx context.Context, idPesanan uuid.UUID) (*model.Pesanan, *model.Transaksi, error) {
	return m.FindByID(ctx, idPesanan)
}

func (m *mockPesananRepo) UpdateStatusAdmin(ctx context.Context, idPesanan uuid.UUID, status model.StatusPesanan, idKurirJemput, idKurirAntar *uuid.UUID) error {
	if m.pesanan == nil || m.pesanan.IDPesanan != idPesanan {
		return sentinel.ErrPesananNotFound
	}
	m.pesanan.StatusPesanan = status
	m.pesanan.IDKurirJemput = idKurirJemput
	m.pesanan.IDKurirAntar = idKurirAntar
	return nil
}

func (m *mockPesananRepo) UpdateTransaksiSnap(ctx context.Context, idTransaksi uuid.UUID, midtransOrderID, snapToken, snapURL string) error {
	if m.trx != nil && m.trx.IDTransaksi == idTransaksi {
		m.trx.MidtransOrderID = midtransOrderID
		m.trx.SnapToken = snapToken
		m.trx.SnapURL = snapURL
	}
	return nil
}

func (m *mockPesananRepo) FindPelangganByUserID(ctx context.Context, userID uuid.UUID) (*model.Pelanggan, error) {
	return m.pelanggan, nil
}

func (m *mockPesananRepo) FindLayananByID(ctx context.Context, id uuid.UUID) (*model.Layanan, error) {
	if m.layanan != nil && m.layanan.IDLayanan == id {
		return m.layanan, nil
	}
	return nil, nil
}

func (m *mockPesananRepo) FindVoucherByID(ctx context.Context, id uuid.UUID) (*model.Voucher, error) {
	return nil, nil
}

func TestMaskPhoneEdgeCases(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"1234", "1234"},
		{"123456", "12**56"},
		{"1234567", "12***67"},
		{"12345678", "12****78"},
		{"081234567890", "0812****7890"},
		{"0812345678901", "0812*****8901"},
	}
	for _, tc := range cases {
		if got := maskPhone(tc.in); got != tc.want {
			t.Errorf("maskPhone(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestValidateAdminTransition(t *testing.T) {
	cases := []struct {
		curr    model.StatusPesanan
		next    model.StatusPesanan
		wantErr bool
	}{
		{model.StatusMenungguPenjemputan, model.StatusMenungguPenjemputan, false},
		{model.StatusMenungguPenjemputan, model.StatusDijemput, false},
		{model.StatusDiproses, model.StatusSiapDiantar, false},
		{model.StatusDiproses, model.StatusDijemput, true},
		{model.StatusSelesai, model.StatusDiproses, true},
		{model.StatusDibatalkan, model.StatusDiproses, true},
		{model.StatusMenungguPembayaranBatal, model.StatusDibatalkan, false},
		{model.StatusMenungguPembayaranBatal, model.StatusDiproses, true},
		{model.StatusMenungguPenjemputan, model.StatusDibatalkan, false},
	}
	for _, tc := range cases {
		err := validateAdminTransition(tc.curr, tc.next)
		if (err != nil) != tc.wantErr {
			t.Errorf("validateAdminTransition(%s -> %s) err=%v, wantErr=%v", tc.curr, tc.next, err, tc.wantErr)
		}
	}
}

func TestGuestCheckoutAndLacak(t *testing.T) {
	layananID := uuid.New()
	repo := &mockPesananRepo{
		layanan: &model.Layanan{
			IDLayanan:    layananID,
			JenisLayanan: "Cuci Komplit",
			Tarif:        decimal.NewFromInt(8000),
		},
	}
	uc := NewPesananUsecase(repo)

	nama := "Dian Pratama"
	telp := "081234567899"
	berat := 3.0
	res, err := uc.CreatePesanan(context.Background(), nil, CreatePesananRequest{
		IDLayanan:      layananID,
		JenisCucian:    "Pakaian",
		BeratPerkiraan: &berat,
		AlamatJemput:   "Jl. Flamboyan",
		NamaPemesan:    &nama,
		NoTelp:         &telp,
	})
	if err != nil {
		t.Fatalf("CreatePesanan guest failed: %v", err)
	}
	if repo.created.pelanggan == nil || repo.created.pelanggan.UserID != nil {
		t.Fatalf("expected guest pelanggan with nil UserID, got %+v", repo.created.pelanggan)
	}
	if repo.created.pelanggan.NamaTamu == nil || *repo.created.pelanggan.NamaTamu != nama {
		t.Fatalf("expected NamaTamu=%q, got %+v", nama, repo.created.pelanggan.NamaTamu)
	}

	repo.pesanan.Pelanggan = *repo.created.pelanggan
	repo.pesanan.CreatedAt = time.Now()

	// Empty phone should fail
	if _, err := uc.LacakPesanan(context.Background(), LacakPesananRequest{
		IDPesanan: res.IDPesanan,
		NoTelp:    "   ",
	}); !errors.Is(err, sentinel.ErrPesananNotFound) {
		t.Fatalf("expected ErrPesananNotFound for empty phone, got %v", err)
	}

	// Mismatched phone should fail
	if _, err := uc.LacakPesanan(context.Background(), LacakPesananRequest{
		IDPesanan: res.IDPesanan,
		NoTelp:    "089999999999",
	}); !errors.Is(err, sentinel.ErrPesananNotFound) {
		t.Fatalf("expected ErrPesananNotFound for wrong phone, got %v", err)
	}

	// Normalized 62 format should match stored 08 format
	lacak, err := uc.LacakPesanan(context.Background(), LacakPesananRequest{
		IDPesanan: res.IDPesanan,
		NoTelp:    "+6281234567899",
	})
	if err != nil {
		t.Fatalf("expected LacakPesanan to succeed, got %v", err)
	}
	if lacak.NoTelpDisamarkan != "0812****7899" {
		t.Fatalf("unexpected masked phone: %s", lacak.NoTelpDisamarkan)
	}
}

type mockMidtransClient struct {
	configured bool
	snapResp   *midtrans.SnapResponse
	snapErr    error
	lastReq    midtrans.SnapRequest
}

func (m *mockMidtransClient) IsConfigured() bool { return m.configured }
func (m *mockMidtransClient) CreateSnapTransaction(ctx context.Context, req midtrans.SnapRequest) (*midtrans.SnapResponse, error) {
	m.lastReq = req
	return m.snapResp, m.snapErr
}
func (m *mockMidtransClient) GetTransactionStatus(ctx context.Context, orderID string) (*midtrans.TransactionStatusResponse, error) {
	return nil, nil
}

func TestCreatePesananGeneratesSnapToken(t *testing.T) {
	layananID := uuid.New()
	repo := &mockPesananRepo{
		layanan: &model.Layanan{
			IDLayanan:    layananID,
			JenisLayanan: "Cuci Setrika",
			Tarif:        decimal.NewFromInt(10000),
		},
	}
	mt := &mockMidtransClient{
		configured: true,
		snapResp: &midtrans.SnapResponse{
			Token:       "snap-tok-123",
			RedirectURL: "https://app.sandbox.midtrans.com/snap/v2/vtweb/snap-tok-123",
		},
	}
	uc := NewPesananUsecaseWithPayment(repo, mt, "https://laundry.example.com")

	nama := "Budi"
	telp := "081234567890"
	berat := 2.0
	res, err := uc.CreatePesanan(context.Background(), nil, CreatePesananRequest{
		IDLayanan:      layananID,
		JenisCucian:    "Kemeja",
		BeratPerkiraan: &berat,
		AlamatJemput:   "Jl. Merdeka 10",
		NamaPemesan:    &nama,
		NoTelp:         &telp,
	})
	if err != nil {
		t.Fatalf("CreatePesanan failed: %v", err)
	}
	if res.Transaksi == nil || res.Transaksi.SnapToken != "snap-tok-123" || res.Transaksi.SnapURL == "" {
		t.Fatalf("expected SnapToken and SnapURL on response, got %+v", res.Transaksi)
	}
	// 2 kg * 10.000 + 5.000 logistik = 25.000
	if mt.lastReq.TransactionDetails.GrossAmount != 25000 {
		t.Fatalf("expected GrossAmount 25000, got %d", mt.lastReq.TransactionDetails.GrossAmount)
	}
	if mt.lastReq.Callbacks == nil || mt.lastReq.Callbacks.Finish == "" {
		t.Fatalf("expected finish callback URL to be set")
	}
}
