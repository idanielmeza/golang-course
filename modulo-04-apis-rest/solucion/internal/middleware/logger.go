package middleware

import (
	"net/http"
	"time"

	"go.uber.org/zap"
)

// responseWriter wraps http.ResponseWriter to capture status code
type responseWriter struct {
	http.ResponseWriter
	status int
	size   int
}

func (rw *responseWriter) WriteHeader(status int) {
	rw.status = status
	rw.ResponseWriter.WriteHeader(status)
}

func (rw *responseWriter) Write(b []byte) (int, error) {
	size, err := rw.ResponseWriter.Write(b)
	rw.size += size
	return size, err
}

// Logger creates a structured logging middleware
func Logger(logger *zap.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			
			// Wrap response writer
			wrapped := &responseWriter{
				ResponseWriter: w,
				status:        200,
			}
			
			// Execute handler
			next.ServeHTTP(wrapped, r)
			
			// Log request
			fields := []zap.Field{
				zap.String("method", r.Method),
				zap.String("path", r.URL.Path),
				zap.String("query", r.URL.RawQuery),
				zap.Int("status", wrapped.status),
				zap.Int("size", wrapped.size),
				zap.Duration("duration", time.Since(start)),
				zap.String("ip", getClientIP(r)),
				zap.String("user_agent", r.UserAgent()),
			}
			
			// Add request ID if present
			if requestID := r.Context().Value("requestID"); requestID != nil {
				fields = append(fields, zap.String("request_id", requestID.(string)))
			}
			
			// Add user ID if authenticated
			if userID := r.Context().Value("userID"); userID != nil {
				fields = append(fields, zap.String("user_id", userID.(string)))
			}
			
			// Log based on status code
			switch {
			case wrapped.status >= 500:
				logger.Error("Server error", fields...)
			case wrapped.status >= 400:
				logger.Warn("Client error", fields...)
			case wrapped.status >= 300:
				logger.Info("Redirection", fields...)
			default:
				logger.Info("Success", fields...)
			}
		})
	}
}

// getClientIP gets the real client IP address
func getClientIP(r *http.Request) string {
	// Check X-Forwarded-For header
	forwarded := r.Header.Get("X-Forwarded-For")
	if forwarded != "" {
		return forwarded
	}
	
	// Check X-Real-IP header
	if realIP := r.Header.Get("X-Real-IP"); realIP != "" {
		return realIP
	}
	
	// Fall back to RemoteAddr
	return r.RemoteAddr
}