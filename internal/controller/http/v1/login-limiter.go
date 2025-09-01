package v1

import (
	"sync"
	"time"
)

type LoginLimiter struct {
	mu         sync.Mutex
	attempts   map[string]int
	timestamps map[string]time.Time
}

func NewLoginLimiter() *LoginLimiter {
	return &LoginLimiter{
		attempts:   make(map[string]int),
		timestamps: make(map[string]time.Time),
	}
}

func (l *LoginLimiter) Increment(ip string) int {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.attempts[ip]++
	l.timestamps[ip] = time.Now()
	return l.attempts[ip]
}

func (l *LoginLimiter) Reset(ip string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.attempts, ip)
	delete(l.timestamps, ip)
}

func (l *LoginLimiter) Get(ip string) (int, time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, ok := l.attempts[ip]; !ok {
		return 0, time.Time{}
	}
	return l.attempts[ip], l.timestamps[ip]
}
