package transaksi

import (
	"context"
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

type TransaksiUsecase interface {
	ProcessMidtransWebhook(ctx context.Context, payload map[string]any) error
	CreateSnapTokenByTransaksiID(ctx context.Context, idTransaksi uuid.UUID, callerID *uuid.UUID, callerRole string, req CreateSnapRequest) (*TransaksiResponse, error)
	CreateSnapTokenByPesananID(ctx context.Context, idPesanan uuid.UUID, callerID *uuid.UUID, callerRole string, req CreateSnapRequest) (*TransaksiResponse, error)
	SyncMidtransStatus(ctx context.Context, idTransaksi uuid.UUID, callerID *uuid.UUID, callerRole string) (*TransaksiResponse, error)
	KonfirmasiKasir(ctx context.Context, idTransaksi uuid.UUID, req KonfirmasiKasirRequest) (*TransaksiResponse, error)
	GetByPesananID(ctx context.Context, idPesanan uuid.UUID) (*TransaksiResponse, error)
	GetMidtransConfig() MidtransConfigResponse
}

type transaksiUsecase struct {
	repo                 TransaksiRepository
	midtransServerKey    string
	midtransClientKey    string
	midtransIsProduction bool
	frontendURL          string
	midtransClient       midtrans.Client
}

func NewTransaksiUsecase(repo TransaksiRepository, midtransServerKey string) TransaksiUsecase {
	return &transaksiUsecase{
		repo:              repo,
		midtransServerKey: midtransServerKey,
		midtransClient:    midtrans.NewClient(midtransServerKey, false),
	}
}

func NewTransaksiUsecaseWithGateway(
	repo TransaksiRepository,
	serverKey, clientKey string,
	isProduction bool,
	frontendURL string,
	mtClient midtrans.Client,
) TransaksiUsecase {
	if mtClient == nil {
		mtClient = midtrans.NewClient(serverKey, isProduction)
	}
	return &transaksiUsecase{
		repo:                 repo,
		midtransServerKey:    serverKey,
		midtransClientKey:    clientKey,
		midtransIsProduction: isProduction,
		frontendURL:          strings.TrimRight(strings.TrimSpace(frontendURL), "/"),
		midtransClient:       mtClient,
	}
}

func (u *transaksiUsecase) GetMidtransConfig() MidtransConfigResponse {
	snapJS := "https://app.sandbox.midtrans.com/snap/snap.js"
	if u.midtransIsProduction {
		snapJS = "https://app.midtrans.com/snap/snap.js"
	}
	return MidtransConfigResponse{
		ClientKey:    u.midtransClientKey,
		IsProduction: u.midtransIsProduction,
		SnapJSURL:    snapJS,
	}
}

func (u *transaksiUsecase) ProcessMidtransWebhook(ctx context.Context, payload map[string]any) error {
	orderIDRaw, ok := payload["order_id"].(string)
	if !ok || orderIDRaw == "" {
		slog.Warn("midtrans webhook missing order_id", "payload", payload)
		return nil
	}

	grossAmount, _ := payload["gross_amount"].(string)
	if u.midtransServerKey != "" {
		statusCode, _ := payload["status_code"].(string)
		signatureKey, _ := payload["signature_key"].(string)

		if !midtrans.VerifySignature(orderIDRaw, statusCode, grossAmount, u.midtransServerKey, signatureKey) {
			slog.Warn("midtrans webhook signature mismatch", "order_id", orderIDRaw)
			return sentinel.ErrUnauthorized
		}
	}

	pesananID, err := parsePesananIDFromOrderID(orderIDRaw)
	if err != nil {
		slog.Warn("midtrans webhook invalid order_id format", "order_id", orderIDRaw)
		return nil
	}

	trx, err := u.findTransaksiForWebhook(ctx, orderIDRaw, pesananID)
	if err != nil {
		slog.Error("gagal mencari transaksi pada webhook midtrans", "error", err, "order_id", orderIDRaw)
		return err
	}

	if trx != nil && grossAmount != "" {
		parsedAmount, parseErr := decimal.NewFromString(grossAmount)
		if parseErr != nil || !parsedAmount.Equal(trx.Nominal) {
			slog.Warn("midtrans webhook gross_amount mismatch",
				"order_id", orderIDRaw,
				"expected", trx.Nominal.String(),
				"got", grossAmount,
			)
			return sentinel.ErrUnauthorized
		}
	}

	trxStatus, _ := payload["transaction_status"].(string)
	fraudStatus, _ := payload["fraud_status"].(string)
	paymentType, _ := payload["payment_type"].(string)

	mappedStatus, waktuBayar := mapMidtransStatus(trxStatus, fraudStatus)

	// Idempotensi: jangan turunkan status transaksi yang sudah lunas akibat webhook terlambat
	if trx != nil && isFinalPaidStatus(trx.StatusPembayaran) && mappedStatus == model.PembayaranPending {
		slog.Info("mengabaikan webhook pending untuk transaksi yang sudah lunas", "id_transaksi", trx.IDTransaksi)
		return nil
	}

	var metodePtr *string
	if cleanMetode := strings.TrimSpace(paymentType); cleanMetode != "" {
		metodePtr = &cleanMetode
	}

	if err := u.repo.UpdateStatusWebhookTx(ctx, pesananID, orderIDRaw, mappedStatus, waktuBayar, metodePtr); err != nil {
		slog.Error("gagal memproses webhook midtrans ke database", "error", err, "id_pesanan", pesananID)
		return err
	}

	return nil
}

func (u *transaksiUsecase) CreateSnapTokenByTransaksiID(
	ctx context.Context,
	idTransaksi uuid.UUID,
	callerID *uuid.UUID,
	callerRole string,
	req CreateSnapRequest,
) (*TransaksiResponse, error) {
	trx, err := u.repo.FindByID(ctx, idTransaksi)
	if err != nil {
		slog.Error("gagal mencari transaksi", "error", err, "id_transaksi", idTransaksi)
		return nil, sentinel.ErrInternalServerError
	}
	if trx == nil {
		return nil, sentinel.ErrTransaksiNotFound
	}
	return u.createSnapForTransaksi(ctx, trx, callerID, callerRole, req)
}

func (u *transaksiUsecase) CreateSnapTokenByPesananID(
	ctx context.Context,
	idPesanan uuid.UUID,
	callerID *uuid.UUID,
	callerRole string,
	req CreateSnapRequest,
) (*TransaksiResponse, error) {
	trx, err := u.repo.FindByPesananID(ctx, idPesanan)
	if err != nil {
		slog.Error("gagal mencari transaksi berdasarkan pesanan", "error", err, "id_pesanan", idPesanan)
		return nil, sentinel.ErrInternalServerError
	}
	if trx == nil {
		return nil, sentinel.ErrTransaksiNotFound
	}
	return u.createSnapForTransaksi(ctx, trx, callerID, callerRole, req)
}

func (u *transaksiUsecase) createSnapForTransaksi(
	ctx context.Context,
	trx *model.Transaksi,
	callerID *uuid.UUID,
	callerRole string,
	req CreateSnapRequest,
) (*TransaksiResponse, error) {
	if u.midtransClient == nil || !u.midtransClient.IsConfigured() {
		return nil, sentinel.ErrPaymentGatewayNotConfigured
	}

	pesanan, err := u.repo.FindPesananDetailByID(ctx, trx.IDPesanan)
	if err != nil {
		slog.Error("gagal mengambil detail pesanan untuk snap", "error", err, "id_pesanan", trx.IDPesanan)
		return nil, sentinel.ErrInternalServerError
	}
	if err := validateOrderOwnership(pesanan, callerID, callerRole); err != nil {
		return nil, err
	}

	if isFinalPaidStatus(trx.StatusPembayaran) {
		return nil, sentinel.ErrInvalidStatusPembayaran
	}
	grossAmount := trx.Nominal.Round(0).IntPart()
	if grossAmount <= 0 {
		return nil, sentinel.ErrInvalidPaymentAmount
	}

	if !req.ForceNew && trx.StatusPembayaran == model.PembayaranPending && trx.SnapToken != "" && trx.SnapURL != "" {
		return toResponse(trx), nil
	}

	orderID := buildMidtransOrderID(trx)
	snapReq := buildSnapRequest(trx, pesanan, orderID, grossAmount, u.frontendURL, req.EnabledPayments)

	snapResp, err := u.midtransClient.CreateSnapTransaction(ctx, snapReq)
	if err != nil {
		slog.Error("gagal membuat snap token midtrans", "error", err, "id_transaksi", trx.IDTransaksi, "order_id", orderID)
		return nil, sentinel.ErrPaymentGatewayFailed
	}

	if err := u.repo.UpdateSnapInfo(ctx, trx.IDTransaksi, orderID, snapResp.Token, snapResp.RedirectURL, model.PembayaranPending); err != nil {
		slog.Error("gagal menyimpan snap info transaksi", "error", err, "id_transaksi", trx.IDTransaksi)
		return nil, sentinel.ErrInternalServerError
	}

	updated, err := u.repo.FindByID(ctx, trx.IDTransaksi)
	if err != nil || updated == nil {
		return nil, sentinel.ErrInternalServerError
	}
	return toResponse(updated), nil
}

func (u *transaksiUsecase) SyncMidtransStatus(
	ctx context.Context,
	idTransaksi uuid.UUID,
	callerID *uuid.UUID,
	callerRole string,
) (*TransaksiResponse, error) {
	if u.midtransClient == nil || !u.midtransClient.IsConfigured() {
		return nil, sentinel.ErrPaymentGatewayNotConfigured
	}

	trx, err := u.repo.FindByID(ctx, idTransaksi)
	if err != nil {
		slog.Error("gagal mencari transaksi untuk sync", "error", err, "id_transaksi", idTransaksi)
		return nil, sentinel.ErrInternalServerError
	}
	if trx == nil {
		return nil, sentinel.ErrTransaksiNotFound
	}

	pesanan, err := u.repo.FindPesananDetailByID(ctx, trx.IDPesanan)
	if err != nil {
		slog.Error("gagal mengambil detail pesanan untuk sync", "error", err, "id_pesanan", trx.IDPesanan)
		return nil, sentinel.ErrInternalServerError
	}
	if err := validateOrderOwnership(pesanan, callerID, callerRole); err != nil {
		return nil, err
	}

	orderID := trx.MidtransOrderID
	if orderID == "" {
		orderID = "IL-" + trx.IDPesanan.String()
	}

	statusResp, err := u.midtransClient.GetTransactionStatus(ctx, orderID)
	if err != nil {
		slog.Error("gagal mengambil status transaksi dari midtrans", "error", err, "order_id", orderID)
		return nil, sentinel.ErrPaymentGatewayFailed
	}

	mappedStatus, waktuBayar := mapMidtransStatus(statusResp.TransactionStatus, statusResp.FraudStatus)
	if isFinalPaidStatus(trx.StatusPembayaran) && mappedStatus == model.PembayaranPending {
		return toResponse(trx), nil
	}

	var metodePtr *string
	if cleanMetode := strings.TrimSpace(statusResp.PaymentType); cleanMetode != "" {
		metodePtr = &cleanMetode
	}

	if err := u.repo.UpdateStatusWebhookTx(ctx, trx.IDPesanan, orderID, mappedStatus, waktuBayar, metodePtr); err != nil {
		slog.Error("gagal memperbarui status sync midtrans", "error", err, "id_transaksi", idTransaksi)
		return nil, sentinel.ErrInternalServerError
	}

	updated, err := u.repo.FindByID(ctx, idTransaksi)
	if err != nil || updated == nil {
		return nil, sentinel.ErrInternalServerError
	}
	return toResponse(updated), nil
}

func (u *transaksiUsecase) KonfirmasiKasir(ctx context.Context, idTransaksi uuid.UUID, req KonfirmasiKasirRequest) (*TransaksiResponse, error) {
	trx, err := u.repo.FindByID(ctx, idTransaksi)
	if err != nil {
		slog.Error("gagal mencari transaksi", "error", err, "id_transaksi", idTransaksi)
		return nil, sentinel.ErrInternalServerError
	}
	if trx == nil {
		return nil, sentinel.ErrTransaksiNotFound
	}
	if trx.StatusPembayaran != model.PembayaranPending {
		return nil, sentinel.ErrInvalidStatusPembayaran
	}

	now := time.Now()
	if err := u.repo.UpdateStatus(ctx, idTransaksi, model.PembayaranSettlement, &now, &req.MetodePembayaran); err != nil {
		slog.Error("gagal konfirmasi transaksi kasir", "error", err, "id_transaksi", idTransaksi)
		return nil, sentinel.ErrInternalServerError
	}

	updated, err := u.repo.FindByID(ctx, idTransaksi)
	if err != nil || updated == nil {
		return nil, sentinel.ErrInternalServerError
	}

	return toResponse(updated), nil
}

func (u *transaksiUsecase) GetByPesananID(ctx context.Context, idPesanan uuid.UUID) (*TransaksiResponse, error) {
	trx, err := u.repo.FindByPesananID(ctx, idPesanan)
	if err != nil {
		slog.Error("gagal mencari transaksi pesanan", "error", err, "id_pesanan", idPesanan)
		return nil, sentinel.ErrInternalServerError
	}
	if trx == nil {
		return nil, sentinel.ErrTransaksiNotFound
	}

	return toResponse(trx), nil
}

func (u *transaksiUsecase) findTransaksiForWebhook(ctx context.Context, orderIDRaw string, pesananID uuid.UUID) (*model.Transaksi, error) {
	trx, err := u.repo.FindByMidtransOrderID(ctx, orderIDRaw)
	if err != nil {
		return nil, err
	}
	if trx != nil {
		return trx, nil
	}
	return u.repo.FindByPesananID(ctx, pesananID)
}

func parsePesananIDFromOrderID(orderIDRaw string) (uuid.UUID, error) {
	cleanID := strings.TrimPrefix(orderIDRaw, "IL-")
	if len(cleanID) > 36 && cleanID[36] == '-' {
		cleanID = cleanID[:36]
	}
	return uuid.Parse(cleanID)
}

func mapMidtransStatus(trxStatus, fraudStatus string) (model.StatusPembayaran, *time.Time) {
	now := time.Now()
	switch strings.ToLower(strings.TrimSpace(trxStatus)) {
	case "capture":
		switch strings.ToLower(strings.TrimSpace(fraudStatus)) {
		case "challenge":
			return model.PembayaranPending, nil
		case "deny":
			return model.PembayaranDeny, nil
		default:
			return model.PembayaranSettlement, &now
		}
	case "settlement":
		return model.PembayaranSettlement, &now
	case "cancel", "refund", "partial_refund":
		return model.PembayaranCancel, nil
	case "expire":
		return model.PembayaranExpired, nil
	case "deny":
		return model.PembayaranDeny, nil
	case "pending":
		return model.PembayaranPending, nil
	default:
		return model.PembayaranPending, nil
	}
}

func isFinalPaidStatus(status model.StatusPembayaran) bool {
	return status == model.PembayaranSettlement || status == model.PembayaranSuccess
}

func validateOrderOwnership(pesanan *model.Pesanan, callerID *uuid.UUID, callerRole string) error {
	if pesanan == nil || strings.EqualFold(callerRole, string(model.AdminRole)) {
		return nil
	}
	if callerID != nil {
		if pesanan.Pelanggan.UserID != nil && *pesanan.Pelanggan.UserID == *callerID {
			return nil
		}
		return sentinel.ErrForbiddenOrderAccess
	}
	// Guest checkout: hanya boleh jika pesanan memang milik tamu (UserID == nil)
	if pesanan.Pelanggan.UserID != nil {
		return sentinel.ErrForbiddenOrderAccess
	}
	return nil
}

func buildMidtransOrderID(trx *model.Transaksi) string {
	if trx.MidtransOrderID == "" && trx.StatusPembayaran == model.PembayaranPending {
		return "IL-" + trx.IDPesanan.String()
	}
	// Suffix 8 karakter menjaga panjang <= 48 karakter (batas Midtrans 50 karakter)
	return fmt.Sprintf("IL-%s-%s", trx.IDPesanan.String(), uuid.NewString()[:8])
}

func buildSnapRequest(
	trx *model.Transaksi,
	pesanan *model.Pesanan,
	orderID string,
	grossAmount int64,
	frontendURL string,
	enabledPayments []string,
) midtrans.SnapRequest {
	itemID := trx.IDPesanan.String()
	itemName := "Pembayaran Laundry Iqbal"
	var customer *midtrans.CustomerDetails

	if pesanan != nil {
		if pesanan.Layanan.IDLayanan != uuid.Nil {
			itemID = pesanan.Layanan.IDLayanan.String()
			if pesanan.Berat != nil {
				itemName = fmt.Sprintf("%s (%.2f kg)", pesanan.Layanan.JenisLayanan, *pesanan.Berat)
			} else {
				itemName = pesanan.Layanan.JenisLayanan
			}
		} else if pesanan.JenisCucian != "" {
			itemName = pesanan.JenisCucian
		}

		c := &midtrans.CustomerDetails{}
		if pesanan.Pelanggan.User != nil {
			c.FirstName = midtrans.TruncateField(pesanan.Pelanggan.User.NamaLengkap, 255)
			c.Email = midtrans.TruncateField(pesanan.Pelanggan.User.Email, 255)
			c.Phone = midtrans.TruncateField(pesanan.Pelanggan.User.NoTelp, 255)
		} else {
			if pesanan.Pelanggan.NamaTamu != nil {
				c.FirstName = midtrans.TruncateField(*pesanan.Pelanggan.NamaTamu, 255)
			}
			if pesanan.Pelanggan.NoTelp != nil {
				c.Phone = midtrans.TruncateField(*pesanan.Pelanggan.NoTelp, 255)
			}
		}
		if c.FirstName != "" || c.Email != "" || c.Phone != "" {
			customer = c
		}
	}

	var callbacks *midtrans.Callbacks
	if frontendURL != "" {
		callbacks = &midtrans.Callbacks{
			Finish: frontendURL + "/pesanan/" + trx.IDPesanan.String(),
		}
	}

	return midtrans.SnapRequest{
		TransactionDetails: midtrans.TransactionDetails{
			OrderID:     orderID,
			GrossAmount: grossAmount,
		},
		ItemDetails: []midtrans.ItemDetail{
			{
				ID:       midtrans.TruncateField(itemID, 50),
				Price:    grossAmount,
				Quantity: 1,
				Name:     midtrans.TruncateField(itemName, 50),
			},
		},
		CustomerDetails: customer,
		EnabledPayments: enabledPayments,
		Callbacks:       callbacks,
	}
}

func toResponse(t *model.Transaksi) *TransaksiResponse {
	return &TransaksiResponse{
		IDTransaksi:      t.IDTransaksi,
		IDPesanan:        t.IDPesanan,
		Nominal:          t.Nominal,
		MetodePembayaran: t.MetodePembayaran,
		StatusPembayaran: t.StatusPembayaran,
		MidtransOrderID:  t.MidtransOrderID,
		SnapToken:        t.SnapToken,
		SnapURL:          t.SnapURL,
		WaktuBayar:       t.WaktuBayar,
		CreatedAt:        t.CreatedAt,
		UpdatedAt:        t.UpdatedAt,
	}
}
