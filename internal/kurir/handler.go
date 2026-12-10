package kurir

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/helper"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/middleware"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/pkg/sentinel"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/pkg/supabase"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type KurirHandler struct {
	usecase KurirUsecase
}

func NewKurirHandler(
	protRouter *gin.RouterGroup,
	ku KurirUsecase,
	mw middleware.AuthMiddleware,
) {
	handler := &KurirHandler{
		usecase: ku,
	}

	group := protRouter.Group("/kurir")
	{
		group.GET("", mw.RequireRole("admin"), handler.GetAllKurir)

		kurirOnly := group.Group("")
		kurirOnly.Use(mw.RequireRole("kurir"))
		{
			kurirOnly.GET("/tugas", handler.GetTugasHariIni)
			kurirOnly.PATCH("/status-aktif", handler.UpdateStatusAktif)
			kurirOnly.PATCH("/pesanan/:id/status", handler.UpdateStatusPesanan)
		}
	}
}

func (h *KurirHandler) GetAllKurir(c *gin.Context) {
	var statusFilter *bool
	if activeParam, exists := c.GetQuery("active"); exists {
		parsedBool, err := strconv.ParseBool(activeParam)
		if err != nil {
			helper.ErrorResponse(c, http.StatusBadRequest, "Parameter query 'active' harus bernilai true atau false", "VALIDATION_ERROR", nil)
			return
		}
		statusFilter = &parsedBool
	}

	res, err := h.usecase.GetAllKurir(c.Request.Context(), statusFilter)
	if err != nil {
		helper.ErrorResponse(c, http.StatusInternalServerError, sentinel.ErrInternalServerError.Error(), "INTERNAL_SERVER_ERROR", nil)
		return
	}

	helper.SuccessResponse(c, http.StatusOK, "Berhasil mengambil daftar kurir", res)
}

func (h *KurirHandler) UpdateStatusAktif(c *gin.Context) {
	kurirID, ok := extractUserID(c)
	if !ok {
		return
	}

	var req UpdateStatusAktifRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		if valErr := helper.FormatValidationError(err); valErr != nil {
			helper.ErrorResponse(c, http.StatusBadRequest, "Validasi input tidak valid", "VALIDATION_ERROR", valErr)
			return
		}
		helper.ErrorResponse(c, http.StatusBadRequest, "Format JSON tidak valid", "VALIDATION_ERROR", nil)
		return
	}

	if err := h.usecase.UpdateStatusAktif(c.Request.Context(), kurirID, *req.IsActive); err != nil {
		if errors.Is(err, sentinel.ErrUserNotFound) {
			helper.ErrorResponse(c, http.StatusNotFound, err.Error(), "NOT_FOUND", nil)
			return
		}
		helper.ErrorResponse(c, http.StatusInternalServerError, sentinel.ErrInternalServerError.Error(), "INTERNAL_SERVER_ERROR", nil)
		return
	}

	statusMsg := "Kurir sekarang aktif bekerja"
	if !*req.IsActive {
		statusMsg = "Status kurir diubah menjadi tidak aktif (tidak hadir)"
	}

	helper.SuccessResponse(c, http.StatusOK, statusMsg, nil)
}

func (h *KurirHandler) GetTugasHariIni(c *gin.Context) {
	kurirID, ok := extractUserID(c)
	if !ok {
		return
	}

	res, err := h.usecase.GetTugasHariIni(c.Request.Context(), kurirID)
	if err != nil {
		helper.ErrorResponse(c, http.StatusInternalServerError, sentinel.ErrInternalServerError.Error(), "INTERNAL_SERVER_ERROR", nil)
		return
	}

	helper.SuccessResponse(c, http.StatusOK, "Berhasil mengambil daftar tugas hari ini", res)
}

func (h *KurirHandler) UpdateStatusPesanan(c *gin.Context) {
	kurirID, ok := extractUserID(c)
	if !ok {
		return
	}

	pesananID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		helper.ErrorResponse(c, http.StatusBadRequest, "ID pesanan tidak valid", "VALIDATION_ERROR", nil)
		return
	}

	var req UpdateStatusPesananRequest
	if err := c.ShouldBind(&req); err != nil {
		if valErr := helper.FormatValidationError(err); valErr != nil {
			helper.ErrorResponse(c, http.StatusBadRequest, "Validasi input tidak valid", "VALIDATION_ERROR", valErr)
			return
		}
		helper.ErrorResponse(c, http.StatusBadRequest, "Input tidak valid", "VALIDATION_ERROR", nil)
		return
	}

	var fileInput *supabase.FileUploadInput
	file, err := c.FormFile("foto")
	if err == nil && file != nil {
		src, openErr := file.Open()
		if openErr != nil {
			helper.ErrorResponse(c, http.StatusBadRequest, "Gagal membuka file foto bukti pengiriman", "VALIDATION_ERROR", nil)
			return
		}
		defer src.Close()

		fileInput = &supabase.FileUploadInput{
			Content:     src,
			Filename:    file.Filename,
			Size:        file.Size,
			ContentType: file.Header.Get("Content-Type"),
		}
	}

	if err := h.usecase.UpdateStatusPesanan(c.Request.Context(), kurirID, pesananID, req, fileInput); err != nil {
		switch {
		case errors.Is(err, sentinel.ErrPesananNotFound):
			helper.ErrorResponse(c, http.StatusNotFound, err.Error(), "NOT_FOUND", nil)
		case errors.Is(err, sentinel.ErrForbiddenOrderAccess):
			helper.ErrorResponse(c, http.StatusForbidden, err.Error(), "FORBIDDEN", nil)
		case errors.Is(err, sentinel.ErrInvalidStatusOrder):
			helper.ErrorResponse(c, http.StatusBadRequest, err.Error(), "INVALID_STATUS_TRANSITION", nil)
		case errors.Is(err, sentinel.ErrBuktiFotoRequired):
			helper.ErrorResponse(c, http.StatusBadRequest, err.Error(), "VALIDATION_ERROR", nil)
		case errors.Is(err, sentinel.ErrFileTooLarge):
			helper.ErrorResponse(c, http.StatusBadRequest, err.Error(), "FILE_TOO_LARGE", nil)
		case errors.Is(err, sentinel.ErrInvalidFileFormat):
			helper.ErrorResponse(c, http.StatusBadRequest, err.Error(), "INVALID_FILE_FORMAT", nil)
		default:
			helper.ErrorResponse(c, http.StatusInternalServerError, sentinel.ErrInternalServerError.Error(), "INTERNAL_SERVER_ERROR", nil)
		}
		return
	}

	helper.SuccessResponse(c, http.StatusOK, "Status pesanan berhasil diperbarui menjadi "+req.StatusPesanan, nil)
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
