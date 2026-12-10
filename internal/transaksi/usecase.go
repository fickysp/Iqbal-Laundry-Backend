package transaksi

import (
	"context"
	"crypto/sha512"
	"crypto/subtle"
	"encoding/hex"
	"log/slog"
	"strings"
	"time"

	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/model"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/pkg/sentinel"
	"github.com/google/uuid"
)

type TransaksiUsecase interface {
	ProcessMidtransWebhook(ctx context.Context, payload map[string]any) error
	KonfirmasiKasir(ctx context.Context, idTransaksi uuid.UUID, req KonfirmasiKasirRequest) (*TransaksiResponse, error)
	GetByPesananID(ctx context.Context, idPesanan uuid.UUID) (*TransaksiResponse, error)
}

type transaksiUsecase struct {
	repo              TransaksiRepository
	midtransServerKey string
}

func NewTransaksiUsecase(repo TransaksiRepository, midtransServerKey string) TransaksiUsecase {
	return &transaksiUsecase{
		repo:              repo,
		midtransServerKey: midtransServerKey,
	}
}

func (u *transaksiUsecase) ProcessMidtransWebhook(ctx context.Context, payload map[string]any) error {
	orderIDRaw, ok := payload["order_id"].(string)
	if !ok || orderIDRaw == "" {
		slog.Warn("midtrans webhook missing order_id", "payload", payload)
		return nil
	}

	if u.midtransServerKey != "" {
		statusCode, _ := payload["status_code"].(string)
		grossAmount, _ := payload["gross_amount"].(string)
		signatureKey, _ := payload["signature_key"].(string)

		sum := sha512.Sum512([]byte(orderIDRaw + statusCode + grossAmount + u.midtransServerKey))
		expectedSig := hex.EncodeToString(sum[:])
		if signatureKey == "" || subtle.ConstantTimeCompare([]byte(strings.ToLower(signatureKey)), []byte(expectedSig)) != 1 {
			slog.Warn("midtrans webhook signature mismatch", "order_id", orderIDRaw)
			return sentinel.ErrUnauthorized
		}
	}

	// Parsing order ID (format: "IL-<UUID>" atau UUID langsung)
	cleanID := strings.TrimPrefix(orderIDRaw, "IL-")
	pesananID, err := uuid.Parse(cleanID)
	if err != nil {
		slog.Warn("midtrans webhook invalid order_id format", "order_id", orderIDRaw)
		return nil
	}

	trxStatus, _ := payload["transaction_status"].(string)
	fraudStatus, _ := payload["fraud_status"].(string)

	var mappedStatus model.StatusPembayaran
	now := time.Now()
	var waktuBayar *time.Time

	switch trxStatus {
	case "capture":
		if fraudStatus == "challenge" {
			mappedStatus = model.PembayaranPending
		} else if fraudStatus == "accept" {
			mappedStatus = model.PembayaranSettlement
			waktuBayar = &now
		}
	case "settlement":
		mappedStatus = model.PembayaranSettlement
		waktuBayar = &now
	case "cancel":
		mappedStatus = model.PembayaranCancel
	case "expire":
		mappedStatus = model.PembayaranExpired
	case "deny":
		mappedStatus = model.PembayaranDeny
	case "pending":
		mappedStatus = model.PembayaranPending
	default:
		mappedStatus = model.PembayaranPending
	}

	if err := u.repo.UpdateStatusWebhookTx(ctx, pesananID, mappedStatus, waktuBayar); err != nil {
		slog.Error("gagal memproses webhook midtrans ke database", "error", err, "id_pesanan", pesananID)
		return err
	}

	return nil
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

func toResponse(t *model.Transaksi) *TransaksiResponse {
	return &TransaksiResponse{
		IDTransaksi:      t.IDTransaksi,
		IDPesanan:        t.IDPesanan,
		Nominal:          t.Nominal,
		MetodePembayaran: t.MetodePembayaran,
		StatusPembayaran: t.StatusPembayaran,
		SnapToken:        t.SnapToken,
		SnapURL:          t.SnapURL,
		WaktuBayar:       t.WaktuBayar,
		CreatedAt:        t.CreatedAt,
		UpdatedAt:        t.UpdatedAt,
	}
}
