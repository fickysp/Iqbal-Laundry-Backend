package middleware

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/helper"
	myjwt "github.com/fickysp/Iqbal-Laundry-Backend.git/pkg/jwt"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type AuthMiddleware interface {
	RequireToken() gin.HandlerFunc
	OptionalToken() gin.HandlerFunc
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

func extractAccessToken(c *gin.Context) string {
	if accToken, err := c.Cookie("access_token"); err == nil && accToken != "" {
		return accToken
	}

	authHeader := strings.TrimSpace(c.GetHeader("Authorization"))
	if len(authHeader) > 7 && strings.EqualFold(authHeader[:7], "Bearer ") {
		return strings.TrimSpace(authHeader[7:])
	}

	return ""
}

func (m *authMiddleware) parseAccessToken(tokenStr string) (*myjwt.Claims, error) {
	claims := &myjwt.Claims{}
	token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(m.jwtSecret), nil
	})
	if err != nil || token == nil || !token.Valid {
		return nil, errors.New("invalid token")
	}

	parsedClaims, ok := token.Claims.(*myjwt.Claims)
	if !ok || parsedClaims.Type != "access_token" {
		return nil, errors.New("invalid access token claims")
	}

	return parsedClaims, nil
}

func (m *authMiddleware) RequireToken() gin.HandlerFunc {
	return func(c *gin.Context) {
		accToken := extractAccessToken(c)
		if accToken == "" {
			slog.Info("access_token tidak ditemukan pada cookie atau header Authorization")
			helper.ErrorResponse(c, http.StatusUnauthorized, "Access token tidak ditemukan", "UNAUTHORIZED", nil)
			c.Abort()
			return
		}

		claims, err := m.parseAccessToken(accToken)
		if err != nil {
			slog.Warn("Validasi access token gagal", "error", err)
			helper.ErrorResponse(c, http.StatusUnauthorized, "Token tidak valid atau kadaluarsa", "UNAUTHORIZED", nil)
			c.Abort()
			return
		}

		c.Set("id_user", claims.IDUser)
		c.Set("role", claims.Role)

		c.Next()
	}
}

func (m *authMiddleware) OptionalToken() gin.HandlerFunc {
	return func(c *gin.Context) {
		accToken := extractAccessToken(c)
		if accToken != "" {
			if claims, err := m.parseAccessToken(accToken); err == nil {
				c.Set("id_user", claims.IDUser)
				c.Set("role", claims.Role)
			}
		}

		c.Next()
	}
}

func (m *authMiddleware) RequireRole(allowedRoles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		roleVal, exists := c.Get("role")
		userRole, ok := roleVal.(string)
		if !exists || !ok {
			helper.ErrorResponse(c, http.StatusUnauthorized, "User role tidak ditemukan atau tidak valid", "UNAUTHORIZED", nil)
			c.Abort()
			return
		}

		for _, role := range allowedRoles {
			if strings.EqualFold(role, userRole) {
				c.Next()
				return
			}
		}

		slog.Warn("Akses role ditolak", "user_role", userRole, "allowed_roles", allowedRoles)
		helper.ErrorResponse(c, http.StatusForbidden, "Akses ditolak untuk role ini", "FORBIDDEN", nil)
		c.Abort()
	}
}
