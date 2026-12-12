package transaksi

import (
	"errors"
	"io"
	"net/http"

	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/helper"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/middleware"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/pkg/sentinel"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type TransaksiHandler struct {
	usecase TransaksiUsecase
}

func NewTransaksiHandler(
	pubRouter *gin.RouterGroup,
	protRouter *gin.RouterGroup,
	tu TransaksiUsecase,
	mw middleware.AuthMiddleware,
) {
	handler := &TransaksiHandler{usecase: tu}

	pubGroup := pubRouter.Group("/transaksi")
	{
		pubGroup.GET("/midtrans/config", handler.GetMidtransConfig)
		pubGroup.POST("/midtrans/webhook", handler.MidtransWebhook)
		pubGroup.POST("/pesanan/:id_pesanan/snap", mw.OptionalToken(), handler.CreateSnapByPesananID)
	}

	protGroup := protRouter.Group("/transaksi")
	{
		protGroup.POST("/:id/snap", handler.CreateSnapByTransaksiID)
		protGroup.POST("/:id/sync", handler.SyncMidtransStatus)
		protGroup.POST("/:id/konfirmasi-kasir", mw.RequireRole("admin"), handler.KonfirmasiKasir)
		protGroup.GET("/pesanan/:id_pesanan", handler.GetByPesananID)
	}
}

func (h *TransaksiHandler) GetMidtransConfig(c *gin.Context) {
	helper.SuccessResponse(c, http.StatusOK, "Berhasil mengambil konfigurasi Midtrans", h.usecase.GetMidtransConfig())
}

func (h *TransaksiHandler) MidtransWebhook(c *gin.Context) {
	var payload map[string]any
	if err := c.ShouldBindJSON(&payload); err != nil {
		helper.ErrorResponse(c, http.StatusBadRequest, "Format JSON tidak valid", "VALIDATION_ERROR", nil)
		return
	}

	if err := h.usecase.ProcessMidtransWebhook(c.Request.Context(), payload); err != nil {
		if errors.Is(err, sentinel.ErrUnauthorized) {
			helper.ErrorResponse(c, http.StatusUnauthorized, "Signature Midtrans tidak valid", "UNAUTHORIZED", nil)
			return
		}
		helper.ErrorResponse(c, http.StatusInternalServerError, sentinel.ErrInternalServerError.Error(), "INTERNAL_SERVER_ERROR", nil)
		return
	}

	helper.SuccessResponse(c, http.StatusOK, "Notifikasi Midtrans berhasil diproses", nil)
}

func (h *TransaksiHandler) CreateSnapByTransaksiID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		helper.ErrorResponse(c, http.StatusBadRequest, "ID transaksi tidak valid", "VALIDATION_ERROR", nil)
		return
	}

	req, ok := bindOptionalSnapRequest(c)
	if !ok {
		return
	}

	callerID, callerRole := extractCaller(c)
	res, err := h.usecase.CreateSnapTokenByTransaksiID(c.Request.Context(), id, callerID, callerRole, req)
	if err != nil {
		handlePaymentError(c, err)
		return
	}

	helper.SuccessResponse(c, http.StatusOK, "Snap token pembayaran berhasil dibuat", res)
}

func (h *TransaksiHandler) CreateSnapByPesananID(c *gin.Context) {
	pesananID, err := uuid.Parse(c.Param("id_pesanan"))
	if err != nil {
		helper.ErrorResponse(c, http.StatusBadRequest, "ID pesanan tidak valid", "VALIDATION_ERROR", nil)
		return
	}

	req, ok := bindOptionalSnapRequest(c)
	if !ok {
		return
	}

	callerID, callerRole := extractCaller(c)
	res, err := h.usecase.CreateSnapTokenByPesananID(c.Request.Context(), pesananID, callerID, callerRole, req)
	if err != nil {
		handlePaymentError(c, err)
		return
	}

	helper.SuccessResponse(c, http.StatusOK, "Snap token pembayaran berhasil dibuat", res)
}

func (h *TransaksiHandler) SyncMidtransStatus(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		helper.ErrorResponse(c, http.StatusBadRequest, "ID transaksi tidak valid", "VALIDATION_ERROR", nil)
		return
	}

	callerID, callerRole := extractCaller(c)
	res, err := h.usecase.SyncMidtransStatus(c.Request.Context(), id, callerID, callerRole)
	if err != nil {
		handlePaymentError(c, err)
		return
	}

	helper.SuccessResponse(c, http.StatusOK, "Status pembayaran berhasil disinkronkan dari Midtrans", res)
}

func (h *TransaksiHandler) KonfirmasiKasir(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		helper.ErrorResponse(c, http.StatusBadRequest, "ID transaksi tidak valid", "VALIDATION_ERROR", nil)
		return
	}

	var req KonfirmasiKasirRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		if valErr := helper.FormatValidationError(err); valErr != nil {
			helper.ErrorResponse(c, http.StatusBadRequest, "Validasi input tidak valid", "VALIDATION_ERROR", valErr)
			return
		}
		helper.ErrorResponse(c, http.StatusBadRequest, "Format JSON tidak valid", "VALIDATION_ERROR", nil)
		return
	}

	res, err := h.usecase.KonfirmasiKasir(c.Request.Context(), id, req)
	if err != nil {
		switch {
		case errors.Is(err, sentinel.ErrTransaksiNotFound):
			helper.ErrorResponse(c, http.StatusNotFound, err.Error(), "NOT_FOUND", nil)
		case errors.Is(err, sentinel.ErrInvalidStatusPembayaran):
			helper.ErrorResponse(c, http.StatusBadRequest, err.Error(), "INVALID_STATUS_TRANSITION", nil)
		default:
			helper.ErrorResponse(c, http.StatusInternalServerError, sentinel.ErrInternalServerError.Error(), "INTERNAL_SERVER_ERROR", nil)
		}
		return
	}

	helper.SuccessResponse(c, http.StatusOK, "Pembayaran tunai kasir berhasil dikonfirmasi", res)
}

func (h *TransaksiHandler) GetByPesananID(c *gin.Context) {
	pesananID, err := uuid.Parse(c.Param("id_pesanan"))
	if err != nil {
		helper.ErrorResponse(c, http.StatusBadRequest, "ID pesanan tidak valid", "VALIDATION_ERROR", nil)
		return
	}

	res, err := h.usecase.GetByPesananID(c.Request.Context(), pesananID)
	if err != nil {
		if errors.Is(err, sentinel.ErrTransaksiNotFound) {
			helper.ErrorResponse(c, http.StatusNotFound, err.Error(), "NOT_FOUND", nil)
			return
		}
		helper.ErrorResponse(c, http.StatusInternalServerError, sentinel.ErrInternalServerError.Error(), "INTERNAL_SERVER_ERROR", nil)
		return
	}

	helper.SuccessResponse(c, http.StatusOK, "Berhasil mengambil data transaksi", res)
}

func bindOptionalSnapRequest(c *gin.Context) (CreateSnapRequest, bool) {
	var req CreateSnapRequest
	if err := c.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
		if valErr := helper.FormatValidationError(err); valErr != nil {
			helper.ErrorResponse(c, http.StatusBadRequest, "Validasi input tidak valid", "VALIDATION_ERROR", valErr)
			return req, false
		}
		helper.ErrorResponse(c, http.StatusBadRequest, "Format JSON tidak valid", "VALIDATION_ERROR", nil)
		return req, false
	}
	return req, true
}

func extractCaller(c *gin.Context) (*uuid.UUID, string) {
	var callerID *uuid.UUID
	if idVal, exists := c.Get("id_user"); exists {
		switch v := idVal.(type) {
		case uuid.UUID:
			callerID = &v
		case string:
			if parsed, err := uuid.Parse(v); err == nil {
				callerID = &parsed
			}
		}
	}
	roleVal, _ := c.Get("role")
	callerRole, _ := roleVal.(string)
	return callerID, callerRole
}

func handlePaymentError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, sentinel.ErrTransaksiNotFound):
		helper.ErrorResponse(c, http.StatusNotFound, err.Error(), "NOT_FOUND", nil)
	case errors.Is(err, sentinel.ErrForbiddenOrderAccess):
		helper.ErrorResponse(c, http.StatusForbidden, err.Error(), "FORBIDDEN", nil)
	case errors.Is(err, sentinel.ErrInvalidStatusPembayaran):
		helper.ErrorResponse(c, http.StatusBadRequest, err.Error(), "INVALID_STATUS_TRANSITION", nil)
	case errors.Is(err, sentinel.ErrInvalidPaymentAmount):
		helper.ErrorResponse(c, http.StatusBadRequest, err.Error(), "VALIDATION_ERROR", nil)
	case errors.Is(err, sentinel.ErrPaymentGatewayNotConfigured):
		helper.ErrorResponse(c, http.StatusServiceUnavailable, err.Error(), "PAYMENT_GATEWAY_NOT_CONFIGURED", nil)
	case errors.Is(err, sentinel.ErrPaymentGatewayFailed):
		helper.ErrorResponse(c, http.StatusBadGateway, err.Error(), "PAYMENT_GATEWAY_ERROR", nil)
	default:
		helper.ErrorResponse(c, http.StatusInternalServerError, sentinel.ErrInternalServerError.Error(), "INTERNAL_SERVER_ERROR", nil)
	}
}
