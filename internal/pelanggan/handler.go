package pelanggan

import (
	"errors"
	"net/http"

	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/helper"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/middleware"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/pkg/sentinel"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type PelangganHandler struct {
	usecase PelangganUsecase
}

func NewPelangganHandler(
	protRouter *gin.RouterGroup,
	pu PelangganUsecase,
	mw middleware.AuthMiddleware,
) {
	handler := &PelangganHandler{usecase: pu}

	group := protRouter.Group("/pelanggan")
	group.Use(mw.RequireRole("user"))
	{
		group.GET("/me", handler.GetProfile)
		group.PATCH("/me", handler.UpdateProfile)
	}
}

func (h *PelangganHandler) GetProfile(c *gin.Context) {
	userID, ok := extractUserID(c)
	if !ok {
		return
	}

	res, err := h.usecase.GetProfile(c.Request.Context(), userID)
	if err != nil {
		if errors.Is(err, sentinel.ErrUserNotFound) {
			helper.ErrorResponse(c, http.StatusNotFound, err.Error(), "NOT_FOUND", nil)
			return
		}
		helper.ErrorResponse(c, http.StatusInternalServerError, sentinel.ErrInternalServerError.Error(), "INTERNAL_SERVER_ERROR", nil)
		return
	}

	helper.SuccessResponse(c, http.StatusOK, "Berhasil mengambil profil pelanggan", res)
}

func (h *PelangganHandler) UpdateProfile(c *gin.Context) {
	userID, ok := extractUserID(c)
	if !ok {
		return
	}

	var req UpdatePelangganProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		if valErr := helper.FormatValidationError(err); valErr != nil {
			helper.ErrorResponse(c, http.StatusBadRequest, "Validasi input tidak valid", "VALIDATION_ERROR", valErr)
			return
		}
		helper.ErrorResponse(c, http.StatusBadRequest, "Format JSON tidak valid", "VALIDATION_ERROR", nil)
		return
	}

	res, err := h.usecase.UpdateProfile(c.Request.Context(), userID, req)
	if err != nil {
		if errors.Is(err, sentinel.ErrUserNotFound) {
			helper.ErrorResponse(c, http.StatusNotFound, err.Error(), "NOT_FOUND", nil)
			return
		}
		helper.ErrorResponse(c, http.StatusInternalServerError, sentinel.ErrInternalServerError.Error(), "INTERNAL_SERVER_ERROR", nil)
		return
	}

	helper.SuccessResponse(c, http.StatusOK, "Profil dan alamat berhasil diperbarui", res)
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
