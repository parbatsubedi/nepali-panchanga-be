package apperr

import (
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// Limiter allows n events per window for each key. It is per process.
type Limiter struct {
	limit  int
	window time.Duration

	mutex sync.Mutex
	seen  map[string]int
	reset time.Time
}

func NewLimiter(limit int, window time.Duration) *Limiter {
	return &Limiter{limit: limit, window: window, seen: map[string]int{}}
}

func (limiter *Limiter) Allow(key string) bool {
	limiter.mutex.Lock()
	defer limiter.mutex.Unlock()
	if now := time.Now(); now.After(limiter.reset) {
		limiter.seen, limiter.reset = map[string]int{}, now.Add(limiter.window)
	}
	limiter.seen[key]++
	return limiter.seen[key] <= limiter.limit
}

// PerIP limits a route by client address.
func (limiter *Limiter) PerIP() gin.HandlerFunc {
	return func(ginContext *gin.Context) {
		if !limiter.Allow(ginContext.ClientIP()) {
			Write(ginContext, nil, TooMany())
		}
	}
}
