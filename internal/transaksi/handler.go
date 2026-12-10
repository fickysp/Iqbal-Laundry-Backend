package transaksi

import (
	"errors"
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
		pubGroup.POST("/midtrans/webhook", handler.MidtransWebhook)
	}

	protGroup := protRouter.Group("/transaksi")
	{
		protGroup.POST("/:id/konfirmasi-kasir", mw.RequireRole("admin"), handler.KonfirmasiKasir)
		protGroup.GET("/pesanan/:id_pesanan", handler.GetByPesananID)
	}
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
