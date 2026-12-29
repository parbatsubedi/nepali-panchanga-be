package apperr

import (
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// Limiter allows n events per window for each key. It is per process.
type Limiter struct {
	n      int
	window time.Duration

	mu    sync.Mutex
	seen  map[string]int
	reset time.Time
}

func NewLimiter(n int, window time.Duration) *Limiter {
	return &Limiter{n: n, window: window, seen: map[string]int{}}
}

func (l *Limiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if now := time.Now(); now.After(l.reset) {
		l.seen, l.reset = map[string]int{}, now.Add(l.window)
	}
	l.seen[key]++
	return l.seen[key] <= l.n
}

// PerIP limits a route by client address.
func (l *Limiter) PerIP() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !l.Allow(c.ClientIP()) {
			Write(c, nil, TooMany())
		}
	}
}
