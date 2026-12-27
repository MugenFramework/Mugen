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

func TestHTTPListener_rateLimitPerIP(t *testing.T) {
	gin.SetMode(gin.TestMode)
	h := NewConfigHttp()
	h.Config.Name = "test-http"
	h.Config.UserAgent = "Mozilla/Opera"
	h.Config.Uris = []string{"/api/v1"}
	h.Teamserver = &recordingTeamserver{}
	h.rateLimit = newAgentIPRateLimiter(2)
	h.GinEngine.POST("/*endpoint", h.request)

	post := func() int {
		req := httptest.NewRequest(http.MethodPost, "/api/v1", strings.NewReader("x"))
		req.Header.Set("User-Agent", "curl/8.0")
		req.RemoteAddr = "203.0.113.7:12345"
		w := httptest.NewRecorder()
		h.GinEngine.ServeHTTP(w, req)
		return w.Code
	}

	if post() != http.StatusNotFound || post() != http.StatusNotFound {
		t.Fatal("first two requests should pass rate limit (still 404 camouflage)")
	}
	if post() != http.StatusNotFound {
		t.Fatalf("third request should 404 when rate limited")
	}
}