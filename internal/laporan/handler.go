package laporan

import (
	"net/http"
	"time"

	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/helper"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/middleware"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/pkg/sentinel"
	"github.com/gin-gonic/gin"
)

type LaporanHandler struct {
	usecase LaporanUsecase
}

func NewLaporanHandler(
	protRouter *gin.RouterGroup,
	lu LaporanUsecase,
	mw middleware.AuthMiddleware,
) {
	handler := &LaporanHandler{usecase: lu}

	group := protRouter.Group("/laporan")
	group.Use(mw.RequireRole("admin"))
	{
		group.GET("/keuangan", handler.GetLaporanKeuangan)
		group.GET("/dashboard", handler.GetDashboardKPI)
	}
}

func (h *LaporanHandler) GetLaporanKeuangan(c *gin.Context) {
	bulanParam := c.Query("bulan")
	if bulanParam != "" {
		if _, err := time.Parse("2006-01", bulanParam); err != nil {
			helper.ErrorResponse(c, http.StatusBadRequest, "Format parameter bulan harus YYYY-MM (contoh: 2026-11)", "VALIDATION_ERROR", nil)
			return
		}
	}

	res, err := h.usecase.GetLaporanBulanan(c.Request.Context(), bulanParam)
	if err != nil {
		helper.ErrorResponse(c, http.StatusInternalServerError, sentinel.ErrInternalServerError.Error(), "INTERNAL_SERVER_ERROR", nil)
		return
	}

	helper.SuccessResponse(c, http.StatusOK, "Berhasil mengambil laporan keuangan bulanan", res)
}

func (h *LaporanHandler) GetDashboardKPI(c *gin.Context) {
	res, err := h.usecase.GetDashboardKPI(c.Request.Context())
	if err != nil {
		helper.ErrorResponse(c, http.StatusInternalServerError, sentinel.ErrInternalServerError.Error(), "INTERNAL_SERVER_ERROR", nil)
		return
	}

	helper.SuccessResponse(c, http.StatusOK, "Berhasil mengambil ringkasan dashboard KPI", res)
}
