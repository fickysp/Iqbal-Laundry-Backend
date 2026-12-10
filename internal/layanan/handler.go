package layanan

import (
	"errors"
	"net/http"

	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/helper"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/middleware"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/pkg/sentinel"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type LayananHandler struct {
	usecase LayananUsecase
}

func NewLayananHandler(
	pubRouter *gin.RouterGroup,
	protRouter *gin.RouterGroup,
	lu LayananUsecase,
	mw middleware.AuthMiddleware,
) {
	handler := &LayananHandler{usecase: lu}

	pubGroup := pubRouter.Group("/layanan")
	{
		pubGroup.GET("", handler.GetAll)
		pubGroup.GET("/:id", handler.GetByID)
	}

	protGroup := protRouter.Group("/layanan")
	protGroup.Use(mw.RequireRole("admin"))
	{
		protGroup.POST("", handler.Create)
		protGroup.PATCH("/:id", handler.Update)
		protGroup.DELETE("/:id", handler.Delete)
	}
}

func (h *LayananHandler) Create(c *gin.Context) {
	var req LayananCreateRequest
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
		if errors.Is(err, sentinel.ErrLayananNameIsUsed) {
			helper.ErrorResponse(c, http.StatusConflict, err.Error(), "CONFLICT", nil)
			return
		}
		if errors.Is(err, sentinel.ErrInvalidTarif) {
			helper.ErrorResponse(c, http.StatusBadRequest, err.Error(), "VALIDATION_ERROR", nil)
			return
		}
		helper.ErrorResponse(c, http.StatusInternalServerError, sentinel.ErrInternalServerError.Error(), "INTERNAL_SERVER_ERROR", nil)
		return
	}

	helper.SuccessResponse(c, http.StatusCreated, "Layanan berhasil ditambahkan", res)
}

func (h *LayananHandler) GetAll(c *gin.Context) {
	res, err := h.usecase.GetAll(c.Request.Context())
	if err != nil {
		helper.ErrorResponse(c, http.StatusInternalServerError, sentinel.ErrInternalServerError.Error(), "INTERNAL_SERVER_ERROR", nil)
		return
	}

	helper.SuccessResponse(c, http.StatusOK, "Berhasil mengambil daftar layanan", res)
}

func (h *LayananHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		helper.ErrorResponse(c, http.StatusBadRequest, "ID layanan tidak valid", "VALIDATION_ERROR", nil)
		return
	}

	res, err := h.usecase.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, sentinel.ErrLayananNotFound) {
			helper.ErrorResponse(c, http.StatusNotFound, err.Error(), "NOT_FOUND", nil)
			return
		}
		helper.ErrorResponse(c, http.StatusInternalServerError, sentinel.ErrInternalServerError.Error(), "INTERNAL_SERVER_ERROR", nil)
		return
	}

	helper.SuccessResponse(c, http.StatusOK, "Berhasil mengambil detail layanan", res)
}

func (h *LayananHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		helper.ErrorResponse(c, http.StatusBadRequest, "ID layanan tidak valid", "VALIDATION_ERROR", nil)
		return
	}

	var req UpdateLayananRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		if valErr := helper.FormatValidationError(err); valErr != nil {
			helper.ErrorResponse(c, http.StatusBadRequest, "Validasi input tidak valid", "VALIDATION_ERROR", valErr)
			return
		}
		helper.ErrorResponse(c, http.StatusBadRequest, "Format JSON tidak valid", "VALIDATION_ERROR", nil)
		return
	}

	res, err := h.usecase.Update(c.Request.Context(), id, req)
	if err != nil {
		if errors.Is(err, sentinel.ErrLayananNotFound) {
			helper.ErrorResponse(c, http.StatusNotFound, err.Error(), "NOT_FOUND", nil)
			return
		}
		if errors.Is(err, sentinel.ErrLayananNameIsUsed) {
			helper.ErrorResponse(c, http.StatusConflict, err.Error(), "CONFLICT", nil)
			return
		}
		if errors.Is(err, sentinel.ErrInvalidTarif) {
			helper.ErrorResponse(c, http.StatusBadRequest, err.Error(), "VALIDATION_ERROR", nil)
			return
		}
		helper.ErrorResponse(c, http.StatusInternalServerError, sentinel.ErrInternalServerError.Error(), "INTERNAL_SERVER_ERROR", nil)
		return
	}

	helper.SuccessResponse(c, http.StatusOK, "Layanan berhasil diperbarui", res)
}

func (h *LayananHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		helper.ErrorResponse(c, http.StatusBadRequest, "ID layanan tidak valid", "VALIDATION_ERROR", nil)
		return
	}

	if err := h.usecase.Delete(c.Request.Context(), id); err != nil {
		if errors.Is(err, sentinel.ErrLayananNotFound) {
			helper.ErrorResponse(c, http.StatusNotFound, err.Error(), "NOT_FOUND", nil)
			return
		}
		helper.ErrorResponse(c, http.StatusInternalServerError, sentinel.ErrInternalServerError.Error(), "INTERNAL_SERVER_ERROR", nil)
		return
	}

	helper.SuccessResponse(c, http.StatusOK, "Layanan berhasil dihapus", nil)
}
