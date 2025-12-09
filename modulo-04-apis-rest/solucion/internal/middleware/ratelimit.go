package middleware

import (
	"net/http"
	"sync"
	"time"

	"golang.org/x/time/rate"
	"task-api/internal/errors"
	"task-api/pkg/response"
)

// IPRateLimiter holds rate limiters for each IP
type IPRateLimiter struct {
	visitors map[string]*visitor
	mu       sync.RWMutex
	rate     rate.Limit
	burst    int
}

type visitor struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

// NewIPRateLimiter creates a new IP rate limiter
func NewIPRateLimiter(requestsPerMinute int, burst int) *IPRateLimiter {
	rl := &IPRateLimiter{
		visitors: make(map[string]*visitor),
		rate:     rate.Limit(requestsPerMinute) / 60, // Convert to per second
		burst:    burst,
	}
	
	// Start cleanup goroutine
	go rl.cleanupVisitors()
	
	return rl
}

// GetLimiter returns the rate limiter for the given IP
func (rl *IPRateLimiter) GetLimiter(ip string) *rate.Limiter {
	rl.mu.RLock()
	v, exists := rl.visitors[ip]
	rl.mu.RUnlock()
	
	if !exists {
		return rl.addVisitor(ip)
	}
	
	// Update last seen
	rl.mu.Lock()
	v.lastSeen = time.Now()
	rl.mu.Unlock()
	
	return v.limiter
}

// addVisitor adds a new visitor
func (rl *IPRateLimiter) addVisitor(ip string) *rate.Limiter {
	limiter := rate.NewLimiter(rl.rate, rl.burst)
	
	rl.mu.Lock()
	rl.visitors[ip] = &visitor{
		limiter:  limiter,
		lastSeen: time.Now(),
	}
	rl.mu.Unlock()
	
	return limiter
}

// cleanupVisitors removes old entries
func (rl *IPRateLimiter) cleanupVisitors() {
	for {
		time.Sleep(time.Minute)
		
		rl.mu.Lock()
		for ip, v := range rl.visitors {
			if time.Since(v.lastSeen) > 3*time.Minute {
				delete(rl.visitors, ip)
			}
		}
		rl.mu.Unlock()
	}
}

// RateLimit creates a rate limiting middleware
func RateLimit(limiter *IPRateLimiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip := getClientIP(r)
			l := limiter.GetLimiter(ip)
			
			if !l.Allow() {
				w.Header().Set("Retry-After", "60")
				response.Error(w, http.StatusTooManyRequests,
					errors.ErrRateLimitExceeded.Code,
					errors.ErrRateLimitExceeded.Message)
				return
			}
			
			next.ServeHTTP(w, r)
		})
	}
}

// RateLimitByUser creates a user-based rate limiting middleware
func RateLimitByUser(limiter *IPRateLimiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Get user ID from context
			userID := GetUserID(r.Context())
			if userID == "" {
				// Fall back to IP-based limiting
				ip := getClientIP(r)
				userID = "anonymous:" + ip
			}
			
			l := limiter.GetLimiter(userID)
			
			if !l.Allow() {
				w.Header().Set("Retry-After", "60")
				response.Error(w, http.StatusTooManyRequests,
					errors.ErrRateLimitExceeded.Code,
					errors.ErrRateLimitExceeded.Message)
				return
			}
			
			next.ServeHTTP(w, r)
		})
	}
}