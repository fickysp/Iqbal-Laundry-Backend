package pesanan

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/helper"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/middleware"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/model"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/pkg/sentinel"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type PesananHandler struct {
	usecase PesananUsecase
}

func NewPesananHandler(
	pubRouter *gin.RouterGroup,
	protRouter *gin.RouterGroup,
	pu PesananUsecase,
	mw middleware.AuthMiddleware,
) {
	handler := &PesananHandler{usecase: pu}

	pubGroup := pubRouter.Group("/pesanan")
	{
		pubGroup.POST("", mw.OptionalToken(), handler.CreatePesanan)
		pubGroup.POST("/lacak", handler.LacakPesanan)
	}

	protGroup := protRouter.Group("/pesanan")
	{
		protGroup.GET("", mw.RequireRole("user", "admin"), handler.GetList)
		protGroup.GET("/:id", handler.GetByID)
		protGroup.PATCH("/:id/status", mw.RequireRole("admin"), handler.UpdateStatusAdmin)
	}
}

func (h *PesananHandler) CreatePesanan(c *gin.Context) {
	var req CreatePesananRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		if valErr := helper.FormatValidationError(err); valErr != nil {
			helper.ErrorResponse(c, http.StatusBadRequest, "Validasi input tidak valid", "VALIDATION_ERROR", valErr)
			return
		}
		helper.ErrorResponse(c, http.StatusBadRequest, "Format JSON tidak valid", "VALIDATION_ERROR", nil)
		return
	}

	var userID *uuid.UUID
	if idVal, exists := c.Get("id_user"); exists {
		switch v := idVal.(type) {
		case uuid.UUID:
			userID = &v
		case string:
			if parsed, err := uuid.Parse(v); err == nil {
				userID = &parsed
			}
		}
	}

	res, err := h.usecase.CreatePesanan(c.Request.Context(), userID, req)
	if err != nil {
		switch {
		case errors.Is(err, sentinel.ErrLayananNotFound), errors.Is(err, sentinel.ErrVoucherNotFound):
			helper.ErrorResponse(c, http.StatusNotFound, err.Error(), "NOT_FOUND", nil)
		case errors.Is(err, sentinel.ErrInvalidVoucherPeriod):
			helper.ErrorResponse(c, http.StatusBadRequest, "Voucher sudah kedaluwarsa atau belum berlaku", "VALIDATION_ERROR", nil)
		case errors.Is(err, sentinel.ErrInternalServerError):
			helper.ErrorResponse(c, http.StatusInternalServerError, err.Error(), "INTERNAL_SERVER_ERROR", nil)
		default:
			helper.ErrorResponse(c, http.StatusBadRequest, err.Error(), "VALIDATION_ERROR", nil)
		}
		return
	}

	helper.SuccessResponse(c, http.StatusCreated, "Pesanan berhasil dibuat", res)
}

func (h *PesananHandler) LacakPesanan(c *gin.Context) {
	var req LacakPesananRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		if valErr := helper.FormatValidationError(err); valErr != nil {
			helper.ErrorResponse(c, http.StatusBadRequest, "Validasi input tidak valid", "VALIDATION_ERROR", valErr)
			return
		}
		helper.ErrorResponse(c, http.StatusBadRequest, "Format JSON tidak valid", "VALIDATION_ERROR", nil)
		return
	}

	res, err := h.usecase.LacakPesanan(c.Request.Context(), req)
	if err != nil {
		if errors.Is(err, sentinel.ErrPesananNotFound) {
			helper.ErrorResponse(c, http.StatusNotFound, "Pesanan tidak ditemukan atau nomor WhatsApp tidak cocok", "NOT_FOUND", nil)
			return
		}
		helper.ErrorResponse(c, http.StatusInternalServerError, sentinel.ErrInternalServerError.Error(), "INTERNAL_SERVER_ERROR", nil)
		return
	}

	helper.SuccessResponse(c, http.StatusOK, "Informasi pelacakan pesanan berhasil ditemukan", res)
}

func (h *PesananHandler) GetList(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	var statusFilter *model.StatusPesanan
	if st := c.Query("status"); st != "" {
		parsedStatus := model.StatusPesanan(st)
		statusFilter = &parsedStatus
	}

	roleVal, _ := c.Get("role")
	role, _ := roleVal.(string)

	if role == "admin" {
		res, total, err := h.usecase.GetAllPesanan(c.Request.Context(), statusFilter, page, limit)
		if err != nil {
			helper.ErrorResponse(c, http.StatusInternalServerError, sentinel.ErrInternalServerError.Error(), "INTERNAL_SERVER_ERROR", nil)
			return
		}

		helper.SuccessWithPagination(c, http.StatusOK, "Berhasil mengambil riwayat pesanan", res, page, limit, total)
		return
	}

	// Pelanggan (user)
	userID, ok := extractUserID(c)
	if !ok {
		return
	}

	res, total, err := h.usecase.GetPesananSaya(c.Request.Context(), userID, statusFilter, page, limit)
	if err != nil {
		helper.ErrorResponse(c, http.StatusInternalServerError, sentinel.ErrInternalServerError.Error(), "INTERNAL_SERVER_ERROR", nil)
		return
	}

	helper.SuccessWithPagination(c, http.StatusOK, "Berhasil mengambil riwayat pesanan", res, page, limit, total)
}

func (h *PesananHandler) GetByID(c *gin.Context) {
	pesananID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		helper.ErrorResponse(c, http.StatusBadRequest, "ID pesanan tidak valid", "VALIDATION_ERROR", nil)
		return
	}

	res, err := h.usecase.GetByID(c.Request.Context(), pesananID)
	if err != nil {
		if errors.Is(err, sentinel.ErrPesananNotFound) {
			helper.ErrorResponse(c, http.StatusNotFound, "Pesanan tidak ditemukan", "NOT_FOUND", nil)
			return
		}
		helper.ErrorResponse(c, http.StatusInternalServerError, sentinel.ErrInternalServerError.Error(), "INTERNAL_SERVER_ERROR", nil)
		return
	}

	helper.SuccessResponse(c, http.StatusOK, "Berhasil mengambil detail pesanan", res)
}

func (h *PesananHandler) UpdateStatusAdmin(c *gin.Context) {
	pesananID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		helper.ErrorResponse(c, http.StatusBadRequest, "ID pesanan tidak valid", "VALIDATION_ERROR", nil)
		return
	}

	var req UpdateStatusPesananAdminRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		if valErr := helper.FormatValidationError(err); valErr != nil {
			helper.ErrorResponse(c, http.StatusBadRequest, "Validasi input tidak valid", "VALIDATION_ERROR", valErr)
			return
		}
		helper.ErrorResponse(c, http.StatusBadRequest, "Format JSON tidak valid", "VALIDATION_ERROR", nil)
		return
	}

	res, err := h.usecase.UpdateStatusAdmin(c.Request.Context(), pesananID, req)
	if err != nil {
		switch {
		case errors.Is(err, sentinel.ErrPesananNotFound):
			helper.ErrorResponse(c, http.StatusNotFound, "Pesanan tidak ditemukan", "NOT_FOUND", nil)
		case errors.Is(err, sentinel.ErrInvalidStatusOrder):
			helper.ErrorResponse(c, http.StatusBadRequest, err.Error(), "INVALID_STATUS_TRANSITION", nil)
		default:
			helper.ErrorResponse(c, http.StatusInternalServerError, sentinel.ErrInternalServerError.Error(), "INTERNAL_SERVER_ERROR", nil)
		}
		return
	}

	helper.SuccessResponse(c, http.StatusOK, "Status pesanan berhasil diperbarui", res)
}

func extractUserID(c *gin.Context) (uuid.UUID, bool) {
	idVal, exists := c.Get("id_user")
	if !exists {
		helper.ErrorResponse(c, http.StatusUnauthorized, "Pengguna tidak terautentikasi", "UNAUTHORIZED", nil)
		return uuid.Nil, false
	}

	switch v := idVal.(type) {
	case uuid.UUID:
		return v, true
	case string:
		parsed, err := uuid.Parse(v)
		if err != nil {
			helper.ErrorResponse(c, http.StatusUnauthorized, "ID pengguna di token tidak valid", "UNAUTHORIZED", nil)
			return uuid.Nil, false
		}
		return parsed, true
	default:
		helper.ErrorResponse(c, http.StatusUnauthorized, "Tipe ID pengguna di token tidak valid", "UNAUTHORIZED", nil)
		return uuid.Nil, false
	}
}
