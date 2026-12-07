package httpapi

import (
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"
)

type rateWindow struct {
	count   int
	resetAt time.Time
}

type rateLimiter struct {
	mu       sync.Mutex
	windows  map[string]rateWindow
	max      int
	window   time.Duration
}

func newRateLimiter(max int, window time.Duration) *rateLimiter {
	return &rateLimiter{windows: make(map[string]rateWindow), max: max, window: window}
}

func (l *rateLimiter) allow(key string, now time.Time) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	for ip, entry := range l.windows {
		if !now.Before(entry.resetAt) {
			delete(l.windows, ip)
		}
	}

	entry, exists := l.windows[key]
	if !exists && len(l.windows) >= 10000 {
		return false, l.window
	}
	if !exists || !now.Before(entry.resetAt) {
		entry = rateWindow{resetAt: now.Add(l.window)}
	}
	if entry.count >= l.max {
		return false, entry.resetAt.Sub(now)
	}
	entry.count++
	l.windows[key] = entry
	return true, entry.resetAt.Sub(now)
}

func (l *rateLimiter) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			ip = r.RemoteAddr
		}
		if ip == "" {
			ip = "unknown"
		}

		allowed, retryAfter := l.allow(ip, time.Now())
		if !allowed {
			seconds := int(retryAfter.Seconds())
			if seconds < 1 {
				seconds = 1
			}
			w.Header().Set("Retry-After", strconv.Itoa(seconds))
			writeJSON(w, http.StatusTooManyRequests, map[string]string{
				"error": "Too many enquiries from this connection. Please wait before trying again.",
			})
			return
		}
		next.ServeHTTP(w, r)
	})
}
