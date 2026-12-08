package httpapi

import (
	"sync"
	"time"
)

type adminAuthAttempt struct {
	failures int
	resetAt time.Time
}

type adminAuthLimiter struct {
	mu sync.Mutex
	attempts map[string]adminAuthAttempt
	limit int
	window time.Duration
}

func newAdminAuthLimiter(limit int, window time.Duration) *adminAuthLimiter {
	return &adminAuthLimiter{attempts: make(map[string]adminAuthAttempt), limit: limit, window: window}
}

func (l *adminAuthLimiter) blocked(key string, now time.Time) (int, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	attempt, ok := l.attempts[key]
	if !ok { return 0, false }
	if !now.Before(attempt.resetAt) {
		delete(l.attempts, key)
		return 0, false
	}
	if attempt.failures < l.limit { return 0, false }
	remaining := int(attempt.resetAt.Sub(now).Seconds())
	if remaining < 1 { remaining = 1 }
	return remaining, true
}

func (l *adminAuthLimiter) recordFailure(key string, now time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.attempts) > 5000 {
		for candidate, attempt := range l.attempts {
			if !now.Before(attempt.resetAt) { delete(l.attempts, candidate) }
		}
	}
	attempt, ok := l.attempts[key]
	if !ok || !now.Before(attempt.resetAt) {
		attempt = adminAuthAttempt{resetAt: now.Add(l.window)}
	}
	attempt.failures++
	l.attempts[key] = attempt
}

func (l *adminAuthLimiter) clear(key string) {
	l.mu.Lock()
	delete(l.attempts, key)
	l.mu.Unlock()
}
