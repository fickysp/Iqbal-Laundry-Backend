package helper

import (
	"math"

	"github.com/gin-gonic/gin"
)

type PaginationMeta struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

type Meta struct {
	Pagination *PaginationMeta `json:"pagination,omitempty"`
}

type ErrorDetail struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type ErrorPayload struct {
	Code    string `json:"code"`
	Details any    `json:"details,omitempty"`
}

type SuccessPayload struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data"`
	Meta    *Meta  `json:"meta,omitempty"`
}

type ErrorResponsePayload struct {
	Success bool          `json:"success"`
	Message string        `json:"message"`
	Error   *ErrorPayload `json:"error,omitempty"`
}

func SuccessResponse(c *gin.Context, statusCode int, message string, data any) {
	c.JSON(statusCode, SuccessPayload{
		Success: true,
		Message: message,
		Data:    data,
	})
}

func SuccessWithPagination(c *gin.Context, statusCode int, message string, data any, page, limit int, total int64) {
	totalPages := 1
	if limit > 0 {
		totalPages = int(math.Ceil(float64(total) / float64(limit)))
	}
	if totalPages < 1 {
		totalPages = 1
	}

	c.JSON(statusCode, SuccessPayload{
		Success: true,
		Message: message,
		Data:    data,
		Meta: &Meta{
			Pagination: &PaginationMeta{
				Page:       page,
				Limit:      limit,
				Total:      total,
				TotalPages: totalPages,
			},
		},
	})
}

func ErrorResponse(c *gin.Context, statusCode int, message string, errorCode string, details any) {
	var errPayload *ErrorPayload
	if errorCode != "" || details != nil {
		errPayload = &ErrorPayload{
			Code:    errorCode,
			Details: details,
		}
	}

	c.JSON(statusCode, ErrorResponsePayload{
		Success: false,
		Message: message,
		Error:   errPayload,
	})
}
