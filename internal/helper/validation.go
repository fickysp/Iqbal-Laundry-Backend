package helper

import (
	"errors"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

// InitValidator registers json/form tag names so validation errors report API field names.
func InitValidator() {
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		v.RegisterTagNameFunc(func(fld reflect.StructField) string {
			for _, tag := range []string{"json", "form"} {
				if raw := fld.Tag.Get(tag); raw != "" {
					name := strings.SplitN(raw, ",", 2)[0]
					if name == "-" {
						return ""
					}
					if name != "" {
						return name
					}
				}
			}
			return strings.ToLower(fld.Name)
		})
	}
}

func FormatValidationError(err error) []ErrorDetail {
	var ve validator.ValidationErrors
	if errors.As(err, &ve) {
		out := make([]ErrorDetail, 0, len(ve))
		for _, fe := range ve {
			field := fe.Field()
			if field == "" {
				field = strings.ToLower(fe.StructField())
			}
			msg := ""
			switch fe.Tag() {
			case "required":
				msg = field + " wajib diisi"
			case "min":
				msg = field + " minimal " + fe.Param() + " karakter"
			case "max":
				msg = field + " maksimal " + fe.Param() + " karakter"
			case "gt":
				msg = field + " harus lebih besar dari " + fe.Param()
			case "gte":
				msg = field + " minimal " + fe.Param()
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
