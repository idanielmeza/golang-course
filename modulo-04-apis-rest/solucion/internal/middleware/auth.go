package middleware

import (
	"context"
	"net/http"
	"strings"

	"task-api/internal/errors"
	"task-api/pkg/auth"
	"task-api/pkg/response"
)

// contextKey is a custom type for context keys
type contextKey string

const (
	// ContextKeyUserID is the context key for user ID
	ContextKeyUserID contextKey = "userID"
	// ContextKeyUserEmail is the context key for user email
	ContextKeyUserEmail contextKey = "userEmail"
	// ContextKeyUserRole is the context key for user role
	ContextKeyUserRole contextKey = "userRole"
)

// Auth creates an authentication middleware
func Auth(jwtManager *auth.JWTManager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Extract token from header
			authHeader := r.Header.Get("Authorization")
			token, err := auth.ExtractTokenFromHeader(authHeader)
			if err != nil {
				response.Error(w, http.StatusUnauthorized, errors.ErrUnauthorized.Code, "Missing or invalid authorization header")
				return
			}
			
			// Validate token
			claims, err := jwtManager.ValidateToken(token, auth.TokenTypeAccess)
			if err != nil {
				response.Error(w, http.StatusUnauthorized, errors.ErrInvalidToken.Code, errors.ErrInvalidToken.Message)
				return
			}
			
			// Add user info to context
			ctx := r.Context()
			ctx = context.WithValue(ctx, ContextKeyUserID, claims.UserID)
			ctx = context.WithValue(ctx, ContextKeyUserEmail, claims.Email)
			ctx = context.WithValue(ctx, ContextKeyUserRole, claims.Role)
			
			// Continue with the request
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireRole creates a middleware that requires a specific role
func RequireRole(roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userRole := GetUserRole(r.Context())
			
			// Check if user has required role
			hasRole := false
			for _, role := range roles {
				if userRole == role {
					hasRole = true
					break
				}
			}
			
			if !hasRole {
				response.Error(w, http.StatusForbidden, 
					errors.ErrInsufficientPermissions.Code, 
					errors.ErrInsufficientPermissions.Message)
				return
			}
			
			next.ServeHTTP(w, r)
		})
	}
}

// OptionalAuth creates an optional authentication middleware
// It validates the token if present but doesn't require it
func OptionalAuth(jwtManager *auth.JWTManager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Check if authorization header exists
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				// No auth header, continue without user context
				next.ServeHTTP(w, r)
				return
			}
			
			// Try to extract and validate token
			token, err := auth.ExtractTokenFromHeader(authHeader)
			if err != nil {
				// Invalid header format, continue without user context
				next.ServeHTTP(w, r)
				return
			}
			
			// Validate token
			claims, err := jwtManager.ValidateToken(token, auth.TokenTypeAccess)
			if err != nil {
				// Invalid token, continue without user context
				next.ServeHTTP(w, r)
				return
			}
			
			// Add user info to context
			ctx := r.Context()
			ctx = context.WithValue(ctx, ContextKeyUserID, claims.UserID)
			ctx = context.WithValue(ctx, ContextKeyUserEmail, claims.Email)
			ctx = context.WithValue(ctx, ContextKeyUserRole, claims.Role)
			
			// Continue with the request
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// Helper functions to extract user info from context

// GetUserID gets the user ID from context
func GetUserID(ctx context.Context) string {
	if userID, ok := ctx.Value(ContextKeyUserID).(string); ok {
		return userID
	}
	return ""
}

// GetUserEmail gets the user email from context
func GetUserEmail(ctx context.Context) string {
	if email, ok := ctx.Value(ContextKeyUserEmail).(string); ok {
		return email
	}
	return ""
}

// GetUserRole gets the user role from context
func GetUserRole(ctx context.Context) string {
	if role, ok := ctx.Value(ContextKeyUserRole).(string); ok {
		return role
	}
	return ""
}

// IsAuthenticated checks if the request is authenticated
func IsAuthenticated(ctx context.Context) bool {
	return GetUserID(ctx) != ""
}

// IsAdmin checks if the authenticated user is an admin
func IsAdmin(ctx context.Context) bool {
	return strings.ToLower(GetUserRole(ctx)) == "admin"
}