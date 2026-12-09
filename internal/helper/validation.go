package helper

import (
	"errors"
	"strings"

	"github.com/go-playground/validator/v10"
)

func FormatValidationError(err error) []ErrorDetail {
	var ve validator.ValidationErrors
	if errors.As(err, &ve) {
		out := make([]ErrorDetail, 0, len(ve))
		for _, fe := range ve {
			field := strings.ToLower(fe.Field())
			msg := ""
			switch fe.Tag() {
			case "required":
				msg = field + " wajib diisi"
			case "min":
				msg = field + " minimal " + fe.Param() + " karakter"
			case "gt":
				msg = field + " harus lebih besar dari " + fe.Param()
			case "email":
				msg = field + " harus berupa email valid"
			case "oneof":
				msg = field + " harus salah satu dari: " + fe.Param()
			default:
				msg = field + " tidak valid"
			}
			out = append(out, ErrorDetail{
				Field:   field,
				Message: msg,
			})
		}
		return out
	}
	return nil
}
