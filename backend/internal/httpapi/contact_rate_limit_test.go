package httpapi

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestRateLimiterAllowsConfiguredRequests(t *testing.T) {
	limiter := newRateLimiter(2, time.Minute)
	now := time.Now()

	if ok, _ := limiter.allow("127.0.0.1", now); !ok {
		t.Fatal("first request should be allowed")
	}
	if ok, _ := limiter.allow("127.0.0.1", now); !ok {
		t.Fatal("second request should be allowed")
	}
	if ok, _ := limiter.allow("127.0.0.1", now); ok {
		t.Fatal("third request should be limited")
	}
	if ok, _ := limiter.allow("127.0.0.1", now.Add(time.Minute)); !ok {
		t.Fatal("request should be allowed after the window resets")
	}
	if ok, _ := limiter.allow("192.0.2.2", now); !ok {
		t.Fatal("a different client should have an independent window")
	}
}

func TestContactEndpointRateLimit(t *testing.T) {
	handler := newTestServer()
	var last *httptest.ResponseRecorder

	for i := 0; i < 9; i++ {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/contact", strings.NewReader("{}"))
		req.Header.Set("Content-Type", "application/json")
		last = httptest.NewRecorder()
		handler.ServeHTTP(last, req)
	}

	if last.Code != http.StatusTooManyRequests {
		t.Fatalf("expected status %d, got %d", http.StatusTooManyRequests, last.Code)
	}
	if last.Header().Get("Retry-After") == "" {
		t.Fatal("expected Retry-After header")
	}
}
