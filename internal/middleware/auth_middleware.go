package middleware

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	myjwt "github.com/fickysp/Iqbal-Laundry-Backend.git/pkg/jwt"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type Response struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

type AuthMiddleware interface {
	RequireToken() gin.HandlerFunc
	RequireRole(allowedRoles ...string) gin.HandlerFunc
}

type authMiddleware struct {
	jwtSecret string
}

func NewAuthMiddleware(jwtSecret string) AuthMiddleware {
	return &authMiddleware{
		jwtSecret: jwtSecret,
	}
}

func (m *authMiddleware) RequireToken() gin.HandlerFunc {
	return func(c *gin.Context) {
		accToken, err := c.Cookie("access_token")
		if accToken == "" || err != nil {
			slog.Info("access_token tidak ditemukan pada cookie")
			c.AbortWithStatusJSON(http.StatusUnauthorized, Response{
				Success: false,
				Message: "Access token tidak ditemukan pada cookie",
			})
			return
		}

		claims := &myjwt.Claims{}

		token, err := jwt.ParseWithClaims(accToken, claims, func(t *jwt.Token) (interface{}, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, errors.New("Unexpected signing method")
			}
			return []byte(m.jwtSecret), nil
		})

		if err != nil || token == nil || !token.Valid {
			slog.Warn("Validasi access token gagal", "error", err)
			c.AbortWithStatusJSON(http.StatusUnauthorized, Response{
				Success: false,
				Message: "Token tidak valid atau kadaluarsa",
			})
			return
		}

		claims, ok := token.Claims.(*myjwt.Claims)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, Response{
				Success: false,
				Message: "Gagal memvalidasi klaim token",
			})
			return
		}

		c.Set("id_user", claims.IDUser)
		c.Set("role", claims.Role)

		c.Next()
	}
}

func (m *authMiddleware) RequireRole(allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		roleVal, exists := c.Get("role")
		userRole, ok := roleVal.(string)
		if !exists || !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, Response{
				Success: false,
				Message: "User role tidak ditemukan atau tidak valid",
			})
			return
		}

		for _, role := range allowedRoles {
			if strings.EqualFold(role, userRole) {
				c.Next()
				return
			}
		}

		slog.Warn("Akses role ditolak", "user_role", userRole, "allowed_roles", allowedRoles)
		c.AbortWithStatusJSON(http.StatusForbidden, Response{
			Success: false,
			Message: "Akses ditolak untuk role ini",
		})
	}
}
