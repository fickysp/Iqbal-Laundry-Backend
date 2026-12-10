package transaksi

import (
	"bytes"
	"context"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/middleware"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/model"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/pkg/sentinel"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type mockTransaksiRepo struct {
	data map[uuid.UUID]*model.Transaksi
}

func (m *mockTransaksiRepo) FindByID(ctx context.Context, id uuid.UUID) (*model.Transaksi, error) {
	return m.data[id], nil
}

func (m *mockTransaksiRepo) FindByPesananID(ctx context.Context, idPesanan uuid.UUID) (*model.Transaksi, error) {
	for _, t := range m.data {
		if t.IDPesanan == idPesanan {
			return t, nil
		}
	}
	return nil, nil
}

func (m *mockTransaksiRepo) UpdateStatus(ctx context.Context, idTransaksi uuid.UUID, status model.StatusPembayaran, waktuBayar *time.Time, metode *string) error {
	trx, ok := m.data[idTransaksi]
	if !ok {
		return sentinel.ErrTransaksiNotFound
	}
	trx.StatusPembayaran = status
	trx.WaktuBayar = waktuBayar
	trx.MetodePembayaran = metode
	return nil
}

func (m *mockTransaksiRepo) UpdateStatusWebhookTx(ctx context.Context, idPesanan uuid.UUID, statusBayar model.StatusPembayaran, waktuBayar *time.Time) error {
	for _, t := range m.data {
		if t.IDPesanan == idPesanan {
			t.StatusPembayaran = statusBayar
			t.WaktuBayar = waktuBayar
		}
	}
	return nil
}

type noopAuthMW struct{}

func (n noopAuthMW) RequireToken() gin.HandlerFunc  { return func(c *gin.Context) { c.Next() } }
func (n noopAuthMW) OptionalToken() gin.HandlerFunc { return func(c *gin.Context) { c.Next() } }
func (n noopAuthMW) RequireRole(allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) { c.Next() }
}
var _ middleware.AuthMiddleware = noopAuthMW{}

func TestMidtransWebhookSignatureAndKonfirmasiKasir(t *testing.T) {
	gin.SetMode(gin.TestMode)

	pesananID := uuid.New()
	trxID := uuid.New()
	repo := &mockTransaksiRepo{
		data: map[uuid.UUID]*model.Transaksi{
			trxID: {
				IDTransaksi:      trxID,
				IDPesanan:        pesananID,
				Nominal:          decimal.NewFromInt(31000),
				StatusPembayaran: model.PembayaranPending,
			},
		},
	}
	serverKey := "SB-Mid-server-TESTKEY"
	uc := NewTransaksiUsecase(repo, serverKey)

	r := gin.New()
	pub := r.Group("/api/v1")
	prot := r.Group("/api/v1")
	NewTransaksiHandler(pub, prot, uc, noopAuthMW{})

	// 1. Bad signature -> 401 UNAUTHORIZED
	badPayload, _ := json.Marshal(map[string]any{
		"order_id":           "IL-" + pesananID.String(),
		"status_code":        "200",
		"gross_amount":       "31000.00",
		"transaction_status": "settlement",
		"signature_key":      "invalid-sig",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/transaksi/midtrans/webhook", bytes.NewReader(badPayload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on bad signature, got %d: %s", w.Code, w.Body.String())
	}

	// 2. Valid signature -> 200 standard envelope
	orderID := "IL-" + pesananID.String()
	sum := sha512.Sum512([]byte(orderID + "200" + "31000.00" + serverKey))
	sig := hex.EncodeToString(sum[:])
	goodPayload, _ := json.Marshal(map[string]any{
		"order_id":           orderID,
		"status_code":        "200",
		"gross_amount":       "31000.00",
		"transaction_status": "settlement",
		"signature_key":      sig,
	})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/transaksi/midtrans/webhook", bytes.NewReader(goodPayload))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 on valid signature, got %d: %s", w.Code, w.Body.String())
	}
	var whResp map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &whResp)
	if whResp["success"] != true || whResp["message"] != "Notifikasi Midtrans berhasil diproses" {
		t.Fatalf("unexpected webhook response: %s", w.Body.String())
	}

	// 3. KonfirmasiKasir on already settled trx -> 400 INVALID_STATUS_TRANSITION
	kasirBody, _ := json.Marshal(map[string]any{"metode_pembayaran": "tunai_counter"})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/transaksi/"+trxID.String()+"/konfirmasi-kasir", bytes.NewReader(kasirBody))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when confirming already settled trx, got %d: %s", w.Code, w.Body.String())
	}

	// 4. KonfirmasiKasir on missing trx -> 404 NOT_FOUND
	req = httptest.NewRequest(http.MethodPost, "/api/v1/transaksi/"+uuid.New().String()+"/konfirmasi-kasir", bytes.NewReader(kasirBody))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown trx, got %d: %s", w.Code, w.Body.String())
	}

	// 5. KonfirmasiKasir on pending trx -> 200 OK with contract message
	repo.data[trxID].StatusPembayaran = model.PembayaranPending
	req = httptest.NewRequest(http.MethodPost, "/api/v1/transaksi/"+trxID.String()+"/konfirmasi-kasir", bytes.NewReader(kasirBody))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 on pending konfirmasi-kasir, got %d: %s", w.Code, w.Body.String())
	}
	var kasirResp map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &kasirResp)
	if kasirResp["message"] != "Pembayaran tunai kasir berhasil dikonfirmasi" {
		t.Fatalf("unexpected konfirmasi-kasir message: %s", w.Body.String())
	}
}
