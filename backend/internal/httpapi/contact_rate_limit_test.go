package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestContactRateLimitReturns429AndRetryAfter(t *testing.T) {
	handler := newTestServer()
	body := `{"name":"Test Client","email":"client@example.com","subject":"Website project","message":"I would like to discuss a new business website project."}`
	for i := 0; i < 5; i++ {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/contact", strings.NewReader(body))
		req.RemoteAddr = "203.0.113.10:1234"
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if rec.Code == http.StatusTooManyRequests { t.Fatalf("request %d was unexpectedly throttled", i+1) }
	}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/contact", strings.NewReader(body))
	req.RemoteAddr = "203.0.113.10:1234"
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusTooManyRequests { t.Fatalf("expected 429, got %d", rec.Code) }
	if rec.Header().Get("Retry-After") == "" { t.Fatal("expected Retry-After header") }
}

func TestContactRateLimitSeparatesClientIPsAndResets(t *testing.T) {
	limiter := newContactRateLimiter(1, time.Minute)
	now := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	if _, ok := limiter.allow("192.0.2.1:1000", "", now); !ok { t.Fatal("first request should pass") }
	if _, ok := limiter.allow("192.0.2.1:1000", "", now.Add(time.Second)); ok { t.Fatal("second request should be throttled") }
	if _, ok := limiter.allow("192.0.2.2:1000", "", now.Add(time.Second)); !ok { t.Fatal("different client should pass") }
	if _, ok := limiter.allow("192.0.2.1:1000", "", now.Add(2*time.Minute)); !ok { t.Fatal("request should pass after the window resets") }
}
