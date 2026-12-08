package httpapi

import (
	"net"
	"strings"
	"sync"
	"time"
)

type contactAttempt struct {
	count int
	resetAt time.Time
}

type contactRateLimiter struct {
	mu sync.Mutex
	attempts map[string]contactAttempt
	limit int
	window time.Duration
}

func newContactRateLimiter(limit int, window time.Duration) *contactRateLimiter {
	return &contactRateLimiter{attempts: make(map[string]contactAttempt), limit: limit, window: window}
}

func (l *contactRateLimiter) allow(remoteAddr, forwardedFor string, now time.Time) (int, bool) {
	ip := clientIP(remoteAddr, forwardedFor)
	l.mu.Lock()
	defer l.mu.Unlock()

	if len(l.attempts) > 5000 {
		for key, attempt := range l.attempts {
			if !now.Before(attempt.resetAt) { delete(l.attempts, key) }
		}
	}
	attempt, exists := l.attempts[ip]
	if !exists || !now.Before(attempt.resetAt) {
		l.attempts[ip] = contactAttempt{count: 1, resetAt: now.Add(l.window)}
		return 0, true
	}
	if attempt.count >= l.limit {
		remaining := int(time.Until(attempt.resetAt).Seconds())
		if remaining < 1 { remaining = 1 }
		return remaining, false
	}
	attempt.count++
	l.attempts[ip] = attempt
	return 0, true
}

func clientIP(remoteAddr, forwardedFor string) string {
	// Render supplies X-Forwarded-For from its proxy. Use the first valid client IP.
	for _, candidate := range strings.Split(forwardedFor, ",") {
		candidate = strings.TrimSpace(candidate)
		if parsed := net.ParseIP(candidate); parsed != nil { return parsed.String() }
	}
	host, _, err := net.SplitHostPort(remoteAddr)
	if err == nil {
		if parsed := net.ParseIP(host); parsed != nil { return parsed.String() }
	}
	if parsed := net.ParseIP(remoteAddr); parsed != nil { return parsed.String() }
	return "unknown"
}
