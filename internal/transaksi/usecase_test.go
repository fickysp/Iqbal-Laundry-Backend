package transaksi

import (
	"bytes"
	"context"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/middleware"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/model"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/pkg/midtrans"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/pkg/sentinel"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type mockTransaksiRepo struct {
	data    map[uuid.UUID]*model.Transaksi
	pesanan map[uuid.UUID]*model.Pesanan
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

func (m *mockTransaksiRepo) FindByMidtransOrderID(ctx context.Context, orderID string) (*model.Transaksi, error) {
	for _, t := range m.data {
		if t.MidtransOrderID == orderID && orderID != "" {
			return t, nil
		}
	}
	return nil, nil
}

func (m *mockTransaksiRepo) FindPesananDetailByID(ctx context.Context, idPesanan uuid.UUID) (*model.Pesanan, error) {
	if m.pesanan == nil {
		return nil, nil
	}
	return m.pesanan[idPesanan], nil
}

func (m *mockTransaksiRepo) UpdateSnapInfo(ctx context.Context, idTransaksi uuid.UUID, midtransOrderID, snapToken, snapURL string, status model.StatusPembayaran) error {
	trx, ok := m.data[idTransaksi]
	if !ok {
		return sentinel.ErrTransaksiNotFound
	}
	trx.MidtransOrderID = midtransOrderID
	trx.SnapToken = snapToken
	trx.SnapURL = snapURL
	trx.StatusPembayaran = status
	return nil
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

func (m *mockTransaksiRepo) UpdateStatusWebhookTx(ctx context.Context, idPesanan uuid.UUID, midtransOrderID string, statusBayar model.StatusPembayaran, waktuBayar *time.Time, metode *string) error {
	for _, t := range m.data {
		if (midtransOrderID != "" && t.MidtransOrderID == midtransOrderID) || t.IDPesanan == idPesanan {
			t.StatusPembayaran = statusBayar
			if waktuBayar != nil {
				t.WaktuBayar = waktuBayar
			}
			if metode != nil && *metode != "" {
				t.MetodePembayaran = metode
			}
		}
	}
	return nil
}

type mockMidtransGateway struct {
	configured bool
	snapResp   *midtrans.SnapResponse
	snapErr    error
	statusResp *midtrans.TransactionStatusResponse
	statusErr  error
	snapCalls  int
	lastReq    midtrans.SnapRequest
}

func (m *mockMidtransGateway) IsConfigured() bool { return m.configured }
func (m *mockMidtransGateway) CreateSnapTransaction(ctx context.Context, req midtrans.SnapRequest) (*midtrans.SnapResponse, error) {
	m.snapCalls++
	m.lastReq = req
	return m.snapResp, m.snapErr
}
func (m *mockMidtransGateway) GetTransactionStatus(ctx context.Context, orderID string) (*midtrans.TransactionStatusResponse, error) {
	return m.statusResp, m.statusErr
}

type noopAuthMW struct{}

func (n noopAuthMW) RequireToken() gin.HandlerFunc  { return func(c *gin.Context) { c.Next() } }
func (n noopAuthMW) OptionalToken() gin.HandlerFunc { return func(c *gin.Context) { c.Next() } }
func (n noopAuthMW) RequireRole(allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) { c.Next() }
}

var _ middleware.AuthMiddleware = noopAuthMW{}

func signMidtrans(orderID, statusCode, grossAmount, serverKey string) string {
	sum := sha512.Sum512([]byte(orderID + statusCode + grossAmount + serverKey))
	return hex.EncodeToString(sum[:])
}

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

	// 2. Valid signature -> 200 standard envelope + updates payment_type
	orderID := "IL-" + pesananID.String()
	sig := signMidtrans(orderID, "200", "31000.00", serverKey)
	goodPayload, _ := json.Marshal(map[string]any{
		"order_id":           orderID,
		"status_code":        "200",
		"gross_amount":       "31000.00",
		"transaction_status": "settlement",
		"payment_type":       "qris",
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
	if repo.data[trxID].MetodePembayaran == nil || *repo.data[trxID].MetodePembayaran != "qris" {
		t.Fatalf("expected metode_pembayaran qris, got %v", repo.data[trxID].MetodePembayaran)
	}

	// 2b. Late pending webhook must NOT downgrade already settled transaction
	pendingSig := signMidtrans(orderID, "201", "31000.00", serverKey)
	latePending, _ := json.Marshal(map[string]any{
		"order_id":           orderID,
		"status_code":        "201",
		"gross_amount":       "31000.00",
		"transaction_status": "pending",
		"signature_key":      pendingSig,
	})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/transaksi/midtrans/webhook", bytes.NewReader(latePending))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK || repo.data[trxID].StatusPembayaran != model.PembayaranSettlement {
		t.Fatalf("late pending webhook downgraded status to %s", repo.data[trxID].StatusPembayaran)
	}

	// 2c. Tampered gross_amount -> 401
	tamperedSig := signMidtrans(orderID, "200", "1000.00", serverKey)
	tamperedPayload, _ := json.Marshal(map[string]any{
		"order_id":           orderID,
		"status_code":        "200",
		"gross_amount":       "1000.00",
		"transaction_status": "settlement",
		"signature_key":      tamperedSig,
	})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/transaksi/midtrans/webhook", bytes.NewReader(tamperedPayload))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on gross_amount mismatch, got %d", w.Code)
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

func TestSnapCreationRetrySyncAndConfig(t *testing.T) {
	gin.SetMode(gin.TestMode)

	pesananID := uuid.New()
	trxID := uuid.New()
	ownerID := uuid.New()
	layananID := uuid.New()
	berat := 2.5

	repo := &mockTransaksiRepo{
		data: map[uuid.UUID]*model.Transaksi{
			trxID: {
				IDTransaksi:      trxID,
				IDPesanan:        pesananID,
				Nominal:          decimal.NewFromInt(25000),
				StatusPembayaran: model.PembayaranPending,
			},
		},
		pesanan: map[uuid.UUID]*model.Pesanan{
			pesananID: {
				IDPesanan:   pesananID,
				JenisCucian: "Bed Cover",
				Berat:       &berat,
				Pelanggan: model.Pelanggan{
					UserID: &ownerID,
					User: &model.User{
						IDUser:      ownerID,
						Email:       "pelanggan@example.com",
						NamaLengkap: "Ani Wijaya",
						NoTelp:      "081234567890",
					},
				},
				Layanan: model.Layanan{
					IDLayanan:    layananID,
					JenisLayanan: "Cuci Komplit",
				},
			},
		},
	}

	gw := &mockMidtransGateway{
		configured: true,
		snapResp: &midtrans.SnapResponse{
			Token:       "snap-token-1",
			RedirectURL: "https://app.sandbox.midtrans.com/snap/v2/vtweb/snap-token-1",
		},
		statusResp: &midtrans.TransactionStatusResponse{
			StatusCode:        "200",
			OrderID:           "IL-" + pesananID.String(),
			GrossAmount:       "25000.00",
			PaymentType:       "bank_transfer",
			TransactionStatus: "settlement",
		},
	}

	serverKey := "SB-Mid-server-TESTKEY"
	uc := NewTransaksiUsecaseWithGateway(repo, serverKey, "SB-Mid-client-KEY", false, "https://laundry.example.com", gw)

	r := gin.New()
	pub := r.Group("/api/v1")
	prot := r.Group("/api/v1")
	authMW := testAuthMW{userID: ownerID, role: "user"}
	prot.Use(authMW.RequireToken())
	NewTransaksiHandler(pub, prot, uc, authMW)

	// 1. Config endpoint
	req := httptest.NewRequest(http.MethodGet, "/api/v1/transaksi/midtrans/config", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for config, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "SB-Mid-client-KEY") {
		t.Fatalf("expected client key in config response: %s", w.Body.String())
	}

	// 2. Create Snap by Pesanan ID
	req = httptest.NewRequest(http.MethodPost, "/api/v1/transaksi/pesanan/"+pesananID.String()+"/snap", nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 on create snap, got %d: %s", w.Code, w.Body.String())
	}
	if gw.snapCalls != 1 || repo.data[trxID].SnapToken != "snap-token-1" {
		t.Fatalf("expected 1 snap call and saved token, got calls=%d token=%s", gw.snapCalls, repo.data[trxID].SnapToken)
	}

	// 3. Calling again without force_new returns cached Snap token (no extra Midtrans call)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/transaksi/pesanan/"+pesananID.String()+"/snap", nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK || gw.snapCalls != 1 {
		t.Fatalf("expected idempotent snap reuse without extra gateway call, calls=%d", gw.snapCalls)
	}

	// 4. Force new generates a suffixed MidtransOrderID so Midtrans won't reject duplicate order_id
	gw.snapResp = &midtrans.SnapResponse{
		Token:       "snap-token-2",
		RedirectURL: "https://app.sandbox.midtrans.com/snap/v2/vtweb/snap-token-2",
	}
	forceBody, _ := json.Marshal(map[string]any{"force_new": true})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/transaksi/pesanan/"+pesananID.String()+"/snap", bytes.NewReader(forceBody))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK || gw.snapCalls != 2 {
		t.Fatalf("expected 200 and 2nd snap call on force_new, code=%d calls=%d", w.Code, gw.snapCalls)
	}
	if !strings.HasPrefix(repo.data[trxID].MidtransOrderID, "IL-"+pesananID.String()+"-") {
		t.Fatalf("expected suffixed retry order_id, got %q", repo.data[trxID].MidtransOrderID)
	}

	// 5. Webhook with suffixed order_id still resolves pesananID and settles
	retryOrderID := repo.data[trxID].MidtransOrderID
	parsedID, err := parsePesananIDFromOrderID(retryOrderID)
	if err != nil || parsedID != pesananID {
		t.Fatalf("parsePesananIDFromOrderID(%q) failed: %v %v", retryOrderID, parsedID, err)
	}

	// 6. Sync status directly from Midtrans API
	protReq := httptest.NewRequest(http.MethodPost, "/api/v1/transaksi/"+trxID.String()+"/sync", nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, protReq)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 on sync, got %d: %s", w.Code, w.Body.String())
	}
	if repo.data[trxID].StatusPembayaran != model.PembayaranSettlement {
		t.Fatalf("expected settlement after sync, got %s", repo.data[trxID].StatusPembayaran)
	}

	// 7. Unauthorized user cannot create Snap token for another user's order
	otherUser := uuid.New()
	if _, err := uc.CreateSnapTokenByPesananID(context.Background(), pesananID, &otherUser, "user", CreateSnapRequest{}); err != sentinel.ErrForbiddenOrderAccess {
		t.Fatalf("expected ErrForbiddenOrderAccess for non-owner, got %v", err)
	}

	// 8. Owner cannot create Snap token after transaction is settled
	if _, err := uc.CreateSnapTokenByPesananID(context.Background(), pesananID, &ownerID, "user", CreateSnapRequest{}); err != sentinel.ErrInvalidStatusPembayaran {
		t.Fatalf("expected ErrInvalidStatusPembayaran for settled order, got %v", err)
	}
}

type testAuthMW struct {
	userID uuid.UUID
	role   string
}

func (a testAuthMW) RequireToken() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set("id_user", a.userID)
		c.Set("role", a.role)
		c.Next()
	}
}
func (a testAuthMW) OptionalToken() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set("id_user", a.userID)
		c.Set("role", a.role)
		c.Next()
	}
}
func (a testAuthMW) RequireRole(allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) { c.Next() }
}
