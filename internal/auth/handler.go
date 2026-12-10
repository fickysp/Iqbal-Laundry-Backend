package auth

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/fickysp/Iqbal-Laundry-Backend.git/config"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/helper"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/internal/middleware"
	"github.com/fickysp/Iqbal-Laundry-Backend.git/pkg/sentinel"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type AuthHandler struct {
	authUsecase AuthUsecase
	cfg         *config.Config
}

func NewAuthHandler(pubRouter *gin.RouterGroup, protRouter *gin.RouterGroup, au AuthUsecase, mw middleware.AuthMiddleware, cfg *config.Config) {
	handler := &AuthHandler{
		authUsecase: au,
		cfg:         cfg,
	}

	group := pubRouter.Group("/auth")
	{
		group.POST("/register", handler.UserRegister)
		group.POST("/login", handler.Login)
		group.POST("/refresh", handler.Refresh)
	}

	protGroup := protRouter.Group("/auth")
	{
		protGroup.POST("/logout", handler.Logout)
		protGroup.POST("/internal/register", mw.RequireRole("admin"), handler.InternalRegister)
	}
}

func (h *AuthHandler) setAuthCookies(c *gin.Context, accessToken, refreshToken, role string, refreshMaxAge int) {
	isSecure := false
	if h.cfg != nil && h.cfg.AppEnv == "production" {
		c.SetSameSite(http.SameSiteNoneMode)
		isSecure = true
	} else {
		c.SetSameSite(http.SameSiteLaxMode)
	}

	accessTokenMaxAge := 60 * 15

	if accessToken != "" {
		c.SetCookie("access_token", accessToken, accessTokenMaxAge, "/", "", isSecure, true)
	}
	if refreshToken != "" {
		c.SetCookie("refresh_token", refreshToken, refreshMaxAge, "/api/v1/auth/refresh", "", isSecure, true)
	}
	if role != "" {
		c.SetCookie("role", role, refreshMaxAge, "/", "", isSecure, false)
	}
}

func (h *AuthHandler) clearAuthCookies(c *gin.Context) {
	isSecure := false
	if h.cfg != nil && h.cfg.AppEnv == "production" {
		c.SetSameSite(http.SameSiteNoneMode)
		isSecure = true
	} else {
		c.SetSameSite(http.SameSiteLaxMode)
	}

	c.SetCookie("access_token", "", -1, "/", "", isSecure, true)
	c.SetCookie("refresh_token", "", -1, "/api/v1/auth/refresh", "", isSecure, true)
	c.SetCookie("role", "", -1, "/", "", isSecure, false)
}

func (h *AuthHandler) UserRegister(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		if valErr := helper.FormatValidationError(err); valErr != nil {
			helper.ErrorResponse(c, http.StatusBadRequest, "Validasi input tidak valid", "VALIDATION_ERROR", valErr)
			return
		}
		helper.ErrorResponse(c, http.StatusBadRequest, "Format JSON tidak valid", "VALIDATION_ERROR", nil)
		return
	}

	resp, err := h.authUsecase.UserRegister(c.Request.Context(), req)
	if err != nil {
		if errors.Is(err, sentinel.ErrEmailIsUsed) || errors.Is(err, sentinel.ErrPhoneIsUsed) {
			helper.ErrorResponse(c, http.StatusConflict, err.Error(), "CONFLICT", nil)
			return
		}

		slog.Error("Gagal melakukan registrasi user", "error", err, "email", req.Email)
		helper.ErrorResponse(c, http.StatusInternalServerError, sentinel.ErrInternalServerError.Error(), "INTERNAL_SERVER_ERROR", nil)
		return
	}

	helper.SuccessResponse(c, http.StatusCreated, "Registrasi pengguna berhasil", resp)
}

func (h *AuthHandler) InternalRegister(c *gin.Context) {
	var req InternalRegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		if valErr := helper.FormatValidationError(err); valErr != nil {
			helper.ErrorResponse(c, http.StatusBadRequest, "Validasi input tidak valid", "VALIDATION_ERROR", valErr)
			return
		}
		helper.ErrorResponse(c, http.StatusBadRequest, "Format JSON tidak valid", "VALIDATION_ERROR", nil)
		return
	}

	resp, err := h.authUsecase.InternalRegister(c.Request.Context(), req)
	if err != nil {
		if errors.Is(err, sentinel.ErrEmailIsUsed) || errors.Is(err, sentinel.ErrPhoneIsUsed) {
			helper.ErrorResponse(c, http.StatusConflict, err.Error(), "CONFLICT", nil)
			return
		}

		slog.Error("Gagal melakukan registrasi internal", "error", err, "email", req.Email)
		helper.ErrorResponse(c, http.StatusInternalServerError, sentinel.ErrInternalServerError.Error(), "INTERNAL_SERVER_ERROR", nil)
		return
	}

	helper.SuccessResponse(c, http.StatusCreated, "Registrasi akun internal berhasil", resp)
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		if valErr := helper.FormatValidationError(err); valErr != nil {
			helper.ErrorResponse(c, http.StatusBadRequest, "Validasi input tidak valid", "VALIDATION_ERROR", valErr)
			return
		}
		helper.ErrorResponse(c, http.StatusBadRequest, "Format JSON tidak valid", "VALIDATION_ERROR", nil)
		return
	}

	resp, err := h.authUsecase.Login(
		c.Request.Context(),
		h.cfg.JWTSecret,
		h.cfg.RefreshSecret,
		req,
	)
	if err != nil {
		slog.Warn("Gagal login", "error", err, "email", req.Email)
		if errors.Is(err, sentinel.ErrInvalidCredentials) {
			helper.ErrorResponse(c, http.StatusUnauthorized, err.Error(), "INVALID_CREDENTIALS", nil)
			return
		}
		if errors.Is(err, sentinel.ErrUserNotFound) {
			helper.ErrorResponse(c, http.StatusNotFound, err.Error(), "NOT_FOUND", nil)
			return
		}

		helper.ErrorResponse(c, http.StatusInternalServerError, sentinel.ErrInternalServerError.Error(), "INTERNAL_SERVER_ERROR", nil)
		return
	}

	maxAgeRefresh := 3600 * 24
	if req.RememberMe {
		maxAgeRefresh = 3600 * 24 * 7
	}

	h.setAuthCookies(c, resp.AccessToken, resp.RefreshToken, resp.Role, maxAgeRefresh)

	helper.SuccessResponse(c, http.StatusOK, "Login berhasil", resp)
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	refreshToken, err := c.Cookie("refresh_token")
	if err != nil || refreshToken == "" {
		authHeader := strings.TrimSpace(c.GetHeader("Authorization"))
		if len(authHeader) > 7 && strings.EqualFold(authHeader[:7], "Bearer ") {
			refreshToken = strings.TrimSpace(authHeader[7:])
		}
	}
	if refreshToken == "" {
		helper.ErrorResponse(c, http.StatusUnauthorized, "Refresh token tidak ditemukan", "UNAUTHORIZED", nil)
		return
	}

	result, err := h.authUsecase.Refresh(c.Request.Context(), refreshToken, h.cfg.JWTSecret, h.cfg.RefreshSecret)
	if err != nil {
		if errors.Is(err, sentinel.ErrUnauthorized) || errors.Is(err, sentinel.ErrInvalidCredentials) {
			h.clearAuthCookies(c)
			helper.ErrorResponse(c, http.StatusUnauthorized, err.Error(), "UNAUTHORIZED", nil)
			return
		}

		helper.ErrorResponse(c, http.StatusInternalServerError, sentinel.ErrInternalServerError.Error(), "INTERNAL_SERVER_ERROR", nil)
		return
	}

	h.setAuthCookies(c, result.AccessToken, "", "", 0)

	helper.SuccessResponse(c, http.StatusOK, "Token akses berhasil diperbarui", nil)
}

func (h *AuthHandler) Logout(c *gin.Context) {
	id, exists := c.Get("id_user")
	if !exists {
		helper.ErrorResponse(c, http.StatusUnauthorized, sentinel.ErrUnauthorized.Error(), "UNAUTHORIZED", nil)
		return
	}

	var userID uuid.UUID
	switch v := id.(type) {
	case uuid.UUID:
		userID = v
	case string:
		parsedID, err := uuid.Parse(v)
		if err != nil {
			helper.ErrorResponse(c, http.StatusBadRequest, "ID user tidak valid", "VALIDATION_ERROR", nil)
			return
		}
		userID = parsedID
	default:
		helper.ErrorResponse(c, http.StatusInternalServerError, sentinel.ErrInternalServerError.Error(), "INTERNAL_SERVER_ERROR", nil)
		return
	}

	if err := h.authUsecase.Logout(c.Request.Context(), userID); err != nil {
		slog.Error("Gagal logout user", "user_id", userID, "error", err)
		helper.ErrorResponse(c, http.StatusInternalServerError, sentinel.ErrInternalServerError.Error(), "INTERNAL_SERVER_ERROR", nil)
		return
	}

	h.clearAuthCookies(c)

	helper.SuccessResponse(c, http.StatusOK, "Logout berhasil", nil)
}
