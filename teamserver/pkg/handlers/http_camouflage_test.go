package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestHTTPListener_rejectsBadUserAgent(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewConfigHttp()
	h.Config.Name = "test-http"
	h.Config.UserAgent = "Mozilla/Opera"
	h.Config.Uris = []string{"/api/v1"}
	h.Teamserver = &recordingTeamserver{}
	h.GinEngine.POST("/*endpoint", h.request)

	req := httptest.NewRequest(http.MethodPost, "/api/v1", strings.NewReader("not-a-frame"))
	req.Header.Set("User-Agent", "curl/8.0")
	w := httptest.NewRecorder()
	h.GinEngine.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", w.Code)
	}
}

func TestHTTPListener_rejectsUnparseableBodyWithCamouflage(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewConfigHttp()
	h.Config.Name = "test-http"
	h.Config.UserAgent = "Mozilla/Opera"
	h.Config.Uris = []string{"/api/v1"}
	h.Teamserver = &recordingTeamserver{}
	h.GinEngine.POST("/*endpoint", h.request)

	req := httptest.NewRequest(http.MethodPost, "/api/v1", strings.NewReader("not-a-frame"))
	req.Header.Set("User-Agent", "Mozilla/Opera")
	w := httptest.NewRecorder()
	h.GinEngine.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404 for invalid agent body", w.Code)
	}
}