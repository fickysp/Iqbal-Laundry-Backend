package voucher

import (
	"errors"
	"net/http"

	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/helper"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/middleware"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/pkg/sentinel"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type VoucherHandler struct {
	usecase VoucherUsecase
}

func NewVoucherHandler(
	pubRouter *gin.RouterGroup,
	protRouter *gin.RouterGroup,
	vu VoucherUsecase,
	mw middleware.AuthMiddleware,
) {
	handler := &VoucherHandler{usecase: vu}

	if pubRouter != nil {
		pubGroup := pubRouter.Group("/voucher")
		{
			pubGroup.POST("/validasi", handler.Validate)
		}
	}

	group := protRouter.Group("/voucher")
	{
		group.GET("", handler.GetAll)
		group.GET("/:id", handler.GetByID)
		group.POST("/validasi", handler.Validate)

		group.POST("", mw.RequireRole("admin"), handler.Create)
		group.PATCH("/:id", mw.RequireRole("admin"), handler.Update)
		group.DELETE("/:id", mw.RequireRole("admin"), handler.Delete)
	}
}

func (h *VoucherHandler) Validate(c *gin.Context) {
	var req VoucherValidateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		if valErr := helper.FormatValidationError(err); valErr != nil {
			helper.ErrorResponse(c, http.StatusBadRequest, "Validasi input tidak valid", "VALIDATION_ERROR", valErr)
			return
		}
		helper.ErrorResponse(c, http.StatusBadRequest, "Format JSON tidak valid", "VALIDATION_ERROR", nil)
		return
	}

	res, err := h.usecase.Validate(c.Request.Context(), req)
	if err != nil {
		if errors.Is(err, sentinel.ErrVoucherNotFound) {
			helper.ErrorResponse(c, http.StatusNotFound, "Voucher tidak ditemukan", "NOT_FOUND", nil)
			return
		}
		if errors.Is(err, sentinel.ErrInvalidVoucherPeriod) {
			helper.ErrorResponse(c, http.StatusBadRequest, "Voucher sudah kedaluwarsa atau belum berlaku", "VALIDATION_ERROR", nil)
			return
		}
		helper.ErrorResponse(c, http.StatusInternalServerError, sentinel.ErrInternalServerError.Error(), "INTERNAL_ERROR", nil)
		return
	}

	helper.SuccessResponse(c, http.StatusOK, "Voucher valid", res)
}

func (h *VoucherHandler) Create(c *gin.Context) {
	var req VoucherCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		if valErr := helper.FormatValidationError(err); valErr != nil {
			helper.ErrorResponse(c, http.StatusBadRequest, "Validasi input tidak valid", "VALIDATION_ERROR", valErr)
			return
		}
		helper.ErrorResponse(c, http.StatusBadRequest, "Format JSON tidak valid", "VALIDATION_ERROR", nil)
		return
	}

	res, err := h.usecase.Create(c.Request.Context(), req)
	if err != nil {
		if errors.Is(err, sentinel.ErrVoucherCodeIsUsed) {
			helper.ErrorResponse(c, http.StatusConflict, err.Error(), "CONFLICT", nil)
			return
		}

		if errors.Is(err, sentinel.ErrInvalidVoucherPeriod) || errors.Is(err, sentinel.ErrInvalidDiscount) {
			helper.ErrorResponse(c, http.StatusBadRequest, err.Error(), "VALIDATION_ERROR", nil)
			return
		}
		helper.ErrorResponse(c, http.StatusInternalServerError, sentinel.ErrInternalServerError.Error(), "INTERNAL_ERROR", nil)
		return
	}

	helper.SuccessResponse(c, http.StatusCreated, "Voucher berhasil ditambahkan", res)
}

func (h *VoucherHandler) GetAll(c *gin.Context) {
	onlyActive := c.Query("active") == "true"

	res, err := h.usecase.GetAll(c.Request.Context(), onlyActive)
	if err != nil {
		helper.ErrorResponse(c, http.StatusInternalServerError, sentinel.ErrInternalServerError.Error(), "INTERNAL_ERROR", nil)
		return
	}

	helper.SuccessResponse(c, http.StatusOK, "Berhasil mengambil daftar voucher", res)
}

func (h *VoucherHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		helper.ErrorResponse(c, http.StatusBadRequest, "ID voucher tidak valid", "VALIDATION_ERROR", nil)
		return
	}

	res, err := h.usecase.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, sentinel.ErrVoucherNotFound) {
			helper.ErrorResponse(c, http.StatusNotFound, err.Error(), "NOT_FOUND", nil)
			return
		}
		helper.ErrorResponse(c, http.StatusInternalServerError, sentinel.ErrInternalServerError.Error(), "INTERNAL_ERROR", nil)
		return
	}

	helper.SuccessResponse(c, http.StatusOK, "Berhasil mengambil detail voucher", res)
}

func (h *VoucherHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		helper.ErrorResponse(c, http.StatusBadRequest, "ID voucher tidak valid", "VALIDATION_ERROR", nil)
		return
	}

	var req UpdateVoucherRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		if valErr := helper.FormatValidationError(err); valErr != nil {
			helper.ErrorResponse(c, http.StatusBadRequest, "Validasi input tidak valid", "VALIDATION_ERROR", valErr)
			return
		}
		helper.ErrorResponse(c, http.StatusBadRequest, "Format JSON tidak valid", "VALIDATION_ERROR", nil)
		return
	}

	if err := h.usecase.Update(c.Request.Context(), id, req); err != nil {
		if errors.Is(err, sentinel.ErrVoucherNotFound) {
			helper.ErrorResponse(c, http.StatusNotFound, err.Error(), "NOT_FOUND", nil)
			return
		}
		if errors.Is(err, sentinel.ErrVoucherCodeIsUsed) {
			helper.ErrorResponse(c, http.StatusConflict, err.Error(), "CONFLICT", nil)
			return
		}
		if errors.Is(err, sentinel.ErrInvalidVoucherPeriod) || errors.Is(err, sentinel.ErrInvalidDiscount) {
			helper.ErrorResponse(c, http.StatusBadRequest, err.Error(), "VALIDATION_ERROR", nil)
			return
		}
		helper.ErrorResponse(c, http.StatusInternalServerError, sentinel.ErrInternalServerError.Error(), "INTERNAL_ERROR", nil)
		return
	}

	helper.SuccessResponse(c, http.StatusOK, "Voucher berhasil diperbarui", nil)
}

func (h *VoucherHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		helper.ErrorResponse(c, http.StatusBadRequest, "ID voucher tidak valid", "VALIDATION_ERROR", nil)
		return
	}

	if err := h.usecase.Delete(c.Request.Context(), id); err != nil {
		if errors.Is(err, sentinel.ErrVoucherNotFound) {
			helper.ErrorResponse(c, http.StatusNotFound, err.Error(), "NOT_FOUND", nil)
			return
		}
		helper.ErrorResponse(c, http.StatusInternalServerError, sentinel.ErrInternalServerError.Error(), "INTERNAL_ERROR", nil)
		return
	}

	helper.SuccessResponse(c, http.StatusOK, "Voucher berhasil dihapus", nil)
}
