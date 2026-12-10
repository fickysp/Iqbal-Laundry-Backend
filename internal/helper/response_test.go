package helper

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestSuccessResponseIncludesNullData(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	SuccessResponse(c, http.StatusOK, "Logout berhasil", nil)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}

	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to unmarshal JSON: %v", err)
	}

	val, exists := body["data"]
	if !exists {
		t.Fatalf("expected 'data' key to be present even when nil, got %s", w.Body.String())
	}
	if val != nil {
		t.Fatalf("expected 'data' to be nil, got %v", val)
	}
	if body["success"] != true {
		t.Fatalf("expected success=true, got %v", body["success"])
	}
}

func TestSuccessWithPagination(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	SuccessWithPagination(c, http.StatusOK, "Berhasil", []string{"a"}, 2, 20, 45)

	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to unmarshal JSON: %v", err)
	}

	meta, ok := body["meta"].(map[string]any)
	if !ok {
		t.Fatalf("expected meta object, got %T", body["meta"])
	}
	pag, ok := meta["pagination"].(map[string]any)
	if !ok {
		t.Fatalf("expected pagination object, got %T", meta["pagination"])
	}
	if pag["page"] != float64(2) || pag["limit"] != float64(20) || pag["total"] != float64(45) || pag["total_pages"] != float64(3) {
		t.Fatalf("unexpected pagination values: %+v", pag)
	}
}

func TestErrorResponseOmitsDataAndIncludesCode(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	ErrorResponse(c, http.StatusBadRequest, "Validasi gagal", "VALIDATION_ERROR", []ErrorDetail{
		{Field: "email", Message: "email wajib diisi"},
	})

	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to unmarshal JSON: %v", err)
	}

	if _, exists := body["data"]; exists {
		t.Fatalf("expected 'data' key to be omitted on error response, got %s", w.Body.String())
	}
	errObj, ok := body["error"].(map[string]any)
	if !ok {
		t.Fatalf("expected error object, got %T", body["error"])
	}
	if errObj["code"] != "VALIDATION_ERROR" {
		t.Fatalf("expected VALIDATION_ERROR, got %v", errObj["code"])
	}
}
