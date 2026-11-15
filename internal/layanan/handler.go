package layanan

import (
	"net/http"

	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/helper"
	"github.com/gin-gonic/gin"
)

type LayananHandler struct {
	layananUsecase LayananUsecase
}

func NewLayananHandler(r *gin.RouterGroup, lU LayananUsecase) {
	handler := &LayananHandler{
		layananUsecase: lU,
	}

	group := r.Group("/layanan")
	{
		group.POST("", handler.CreateLayanan)
	}
}

func (h *LayananHandler) CreateLayanan(c *gin.Context) {
	var req LayananCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		if valErr := helper.FormatValidationError(err); valErr != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "Validasi input tidak valid",
				"errors":  valErr,
			})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Format JSON tidak valid",
		})
		return
	}

	if err := h.layananUsecase.Create(c.Request.Context(), req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Terjadi masalah pada server",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Layanan berhasil ditambahkan",
	})
}
