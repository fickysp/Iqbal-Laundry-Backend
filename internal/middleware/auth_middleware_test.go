package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	myjwt "github.com/fickysp/Iqbal-Laundry-Backend.git/pkg/jwt"
	"github.com/gin-gonic/gin"
)

func TestRequireTokenAndOptionalToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	secret := "test-secret"
	mw := NewAuthMiddleware(secret)

	accessToken, err := myjwt.GenerateAccessToken("user-123", "user", time.Now(), secret)
	if err != nil {
		t.Fatalf("failed to generate access token: %v", err)
	}
	refreshToken, err := myjwt.GenerateRefreshToken("user-123", "user", time.Now(), secret, false)
	if err != nil {
		t.Fatalf("failed to generate refresh token: %v", err)
	}

	r := gin.New()
	r.GET("/protected", mw.RequireToken(), func(c *gin.Context) {
		id, _ := c.Get("id_user")
		c.JSON(http.StatusOK, gin.H{"id_user": id})
	})
	r.GET("/optional", mw.OptionalToken(), func(c *gin.Context) {
		id, exists := c.Get("id_user")
		c.JSON(http.StatusOK, gin.H{"has_user": exists, "id_user": id})
	})
	r.GET("/admin", mw.RequireToken(), mw.RequireRole("admin"), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	// 1. RequireToken with cookie
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.AddCookie(&http.Cookie{Name: "access_token", Value: accessToken})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 with cookie, got %d: %s", w.Code, w.Body.String())
	}

	// 2. RequireToken with Bearer header
	req = httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+accessToken)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 with bearer, got %d: %s", w.Code, w.Body.String())
	}

	// 3. RequireToken rejects refresh token with standard error code UNAUTHORIZED
	req = httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+refreshToken)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for refresh token, got %d", w.Code)
	}
	var errResp map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &errResp); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if errObj, ok := errResp["error"].(map[string]any); !ok || errObj["code"] != "UNAUTHORIZED" {
		t.Fatalf("expected UNAUTHORIZED error code, got %s", w.Body.String())
	}

	// 4. OptionalToken allows guest without token
	req = httptest.NewRequest(http.MethodGet, "/optional", nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 on optional without token, got %d", w.Code)
	}
	var optResp map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &optResp)
	if optResp["has_user"] != false {
		t.Fatalf("expected has_user=false for guest, got %v", optResp)
	}

	// 5. OptionalToken attaches user with Bearer token
	req = httptest.NewRequest(http.MethodGet, "/optional", nil)
	req.Header.Set("Authorization", "Bearer "+accessToken)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	_ = json.Unmarshal(w.Body.Bytes(), &optResp)
	if optResp["has_user"] != true || optResp["id_user"] != "user-123" {
		t.Fatalf("expected authenticated user-123, got %v", optResp)
	}

	// 6. RequireRole returns 403 FORBIDDEN in standard format
	req = httptest.NewRequest(http.MethodGet, "/admin", nil)
	req.Header.Set("Authorization", "Bearer "+accessToken)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for user on admin route, got %d", w.Code)
	}
	_ = json.Unmarshal(w.Body.Bytes(), &errResp)
	if errObj, ok := errResp["error"].(map[string]any); !ok || errObj["code"] != "FORBIDDEN" {
		t.Fatalf("expected FORBIDDEN error code, got %s", w.Body.String())
	}
}
