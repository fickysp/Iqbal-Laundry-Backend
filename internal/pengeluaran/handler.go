package pengeluaran

import (
	"errors"
	"net/http"
	"time"

	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/helper"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/middleware"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/model"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/pkg/sentinel"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type PengeluaranHandler struct {
	usecase PengeluaranUsecase
}

func NewPengeluaranHandler(
	protRouter *gin.RouterGroup,
	pu PengeluaranUsecase,
	mw middleware.AuthMiddleware,
) {
	handler := &PengeluaranHandler{usecase: pu}

	group := protRouter.Group("/pengeluaran")
	group.Use(mw.RequireRole("admin"))
	{
		group.POST("", handler.Create)
		group.GET("", handler.GetAll)
		group.GET("/ringkasan-logistik", handler.GetRingkasanLogistikBulanan)
		group.GET("/:id", handler.GetByID)
		group.PATCH("/:id", handler.Update)
		group.DELETE("/:id", handler.Delete)
	}
}

func (h *PengeluaranHandler) Create(c *gin.Context) {
	var req CreatePengeluaranRequest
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
		if errors.Is(err, sentinel.ErrInvalidNominal) {
			helper.ErrorResponse(c, http.StatusBadRequest, err.Error(), "VALIDATION_ERROR", nil)
			return
		}
		helper.ErrorResponse(c, http.StatusInternalServerError, sentinel.ErrInternalServerError.Error(), "INTERNAL_ERROR", nil)
		return
	}

	helper.SuccessResponse(c, http.StatusCreated, "Pengeluaran berhasil dicatat", res)
}

func (h *PengeluaranHandler) GetAll(c *gin.Context) {
	kategori := model.KategoriPengeluaran(c.Query("kategori"))

	var startDate, endDate *time.Time
	if startParam := c.Query("start_date"); startParam != "" {
		parsedStart, err := time.Parse("2006-01-02", startParam)
		if err != nil {
			helper.ErrorResponse(c, http.StatusBadRequest, "Format start_date harus YYYY-MM-DD", "VALIDATION_ERROR", nil)
			return
		}
		startDate = &parsedStart
	}

	if endParam := c.Query("end_date"); endParam != "" {
		parsedEnd, err := time.Parse("2006-01-02", endParam)
		if err != nil {
			helper.ErrorResponse(c, http.StatusBadRequest, "Format end_date harus YYYY-MM-DD", "VALIDATION_ERROR", nil)
			return
		}
		endOfDay := parsedEnd.Add(23*time.Hour + 59*time.Minute + 59*time.Second)
		endDate = &endOfDay
	}

	res, err := h.usecase.GetAll(c.Request.Context(), kategori, startDate, endDate)
	if err != nil {
		if errors.Is(err, sentinel.ErrInvalidDateRange) {
			helper.ErrorResponse(c, http.StatusBadRequest, err.Error(), "VALIDATION_ERROR", nil)
			return
		}
		helper.ErrorResponse(c, http.StatusInternalServerError, sentinel.ErrInternalServerError.Error(), "INTERNAL_ERROR", nil)
		return
	}

	helper.SuccessResponse(c, http.StatusOK, "Berhasil mengambil daftar pengeluaran", res)
}

func (h *PengeluaranHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		helper.ErrorResponse(c, http.StatusBadRequest, "ID pengeluaran tidak valid", "VALIDATION_ERROR", nil)
		return
	}

	res, err := h.usecase.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, sentinel.ErrPengeluaranNotFound) {
			helper.ErrorResponse(c, http.StatusNotFound, err.Error(), "NOT_FOUND", nil)
			return
		}
		helper.ErrorResponse(c, http.StatusInternalServerError, sentinel.ErrInternalServerError.Error(), "INTERNAL_ERROR", nil)
		return
	}

	helper.SuccessResponse(c, http.StatusOK, "Berhasil mengambil detail pengeluaran", res)
}

func (h *PengeluaranHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		helper.ErrorResponse(c, http.StatusBadRequest, "ID pengeluaran tidak valid", "VALIDATION_ERROR", nil)
		return
	}

	var req UpdatePengeluaranRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		if valErr := helper.FormatValidationError(err); valErr != nil {
			helper.ErrorResponse(c, http.StatusBadRequest, "Validasi input tidak valid", "VALIDATION_ERROR", valErr)
			return
		}
		helper.ErrorResponse(c, http.StatusBadRequest, "Format JSON tidak valid", "VALIDATION_ERROR", nil)
		return
	}

	if err := h.usecase.Update(c.Request.Context(), id, req); err != nil {
		if errors.Is(err, sentinel.ErrPengeluaranNotFound) {
			helper.ErrorResponse(c, http.StatusNotFound, err.Error(), "NOT_FOUND", nil)
			return
		}
		if errors.Is(err, sentinel.ErrInvalidNominal) {
			helper.ErrorResponse(c, http.StatusBadRequest, err.Error(), "VALIDATION_ERROR", nil)
			return
		}
		helper.ErrorResponse(c, http.StatusInternalServerError, sentinel.ErrInternalServerError.Error(), "INTERNAL_ERROR", nil)
		return
	}

	helper.SuccessResponse(c, http.StatusOK, "Data pengeluaran berhasil diperbarui", nil)
}

func (h *PengeluaranHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		helper.ErrorResponse(c, http.StatusBadRequest, "ID pengeluaran tidak valid", "VALIDATION_ERROR", nil)
		return
	}

	if err := h.usecase.Delete(c.Request.Context(), id); err != nil {
		if errors.Is(err, sentinel.ErrPengeluaranNotFound) {
			helper.ErrorResponse(c, http.StatusNotFound, err.Error(), "NOT_FOUND", nil)
			return
		}
		helper.ErrorResponse(c, http.StatusInternalServerError, sentinel.ErrInternalServerError.Error(), "INTERNAL_ERROR", nil)
		return
	}

	helper.SuccessResponse(c, http.StatusOK, "Data pengeluaran berhasil dihapus", nil)
}

func (h *PengeluaranHandler) GetRingkasanLogistikBulanan(c *gin.Context) {
	now := time.Now()
	year := now.Year()
	month := now.Month()

	if periodeParam := c.Query("periode"); periodeParam != "" {
		parsedPeriode, err := time.Parse("2006-01", periodeParam)
		if err != nil {
			helper.ErrorResponse(c, http.StatusBadRequest, "Format parameter periode harus YYYY-MM (contoh: 2026-11)", "VALIDATION_ERROR", nil)
			return
		}
		year = parsedPeriode.Year()
		month = parsedPeriode.Month()
	}

	res, err := h.usecase.GetRingkasanLogistikBulanan(c.Request.Context(), year, month)
	if err != nil {
		helper.ErrorResponse(c, http.StatusInternalServerError, sentinel.ErrInternalServerError.Error(), "INTERNAL_ERROR", nil)
		return
	}

	helper.SuccessResponse(c, http.StatusOK, "Berhasil mengambil ringkasan pengeluaran logistik bulanan", res)
}
