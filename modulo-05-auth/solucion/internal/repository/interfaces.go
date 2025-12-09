package repository

import (
	"context"
	"time"
	
	"auth-system/internal/domain"
)

// UserRepository defines the interface for user data operations
type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	GetByID(ctx context.Context, id string) (*domain.User, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	GetByUsername(ctx context.Context, username string) (*domain.User, error)
	Update(ctx context.Context, user *domain.User) error
	Delete(ctx context.Context, id string) error
	
	// Password history
	AddPasswordToHistory(ctx context.Context, userID string, passwordHash string) error
	GetPasswordHistory(ctx context.Context, userID string, limit int) ([]string, error)
}

// OAuth2Repository defines the interface for OAuth2 account operations
type OAuth2Repository interface {
	Create(ctx context.Context, account *domain.OAuth2Account) error
	GetByProviderID(ctx context.Context, provider, providerID string) (*domain.OAuth2Account, error)
	GetUserAccounts(ctx context.Context, userID string) ([]*domain.OAuth2Account, error)
	Delete(ctx context.Context, userID, provider string) error
	Update(ctx context.Context, account *domain.OAuth2Account) error
}

// SessionRepository defines the interface for session operations
type SessionRepository interface {
	Create(ctx context.Context, session *domain.Session) error
	GetByID(ctx context.Context, id string) (*domain.Session, error)
	GetUserSessions(ctx context.Context, userID string) ([]*domain.Session, error)
	Update(ctx context.Context, session *domain.Session) error
	Revoke(ctx context.Context, id string) error
	RevokeAllUserSessions(ctx context.Context, userID string) error
	CleanExpired(ctx context.Context) error
}

// AuditRepository defines the interface for audit log operations
type AuditRepository interface {
	Create(ctx context.Context, log *domain.AuditLog) error
	GetUserLogs(ctx context.Context, userID string, limit int) ([]*domain.AuditLog, error)
	GetLogsByAction(ctx context.Context, action domain.AuditAction, from, to time.Time) ([]*domain.AuditLog, error)
	GetSecurityEvents(ctx context.Context, severity domain.SecuritySeverity, limit int) ([]*domain.SecurityEvent, error)
}

// TokenRepository defines the interface for token operations (blacklist, CSRF, etc.)
type TokenRepository interface {
	// Token blacklist
	BlacklistToken(ctx context.Context, tokenID string, expiresAt time.Time) error
	IsTokenBlacklisted(ctx context.Context, tokenID string) (bool, error)
	
	// CSRF tokens
	SaveCSRFToken(ctx context.Context, sessionID, token string, expiresAt time.Time) error
	GetCSRFToken(ctx context.Context, sessionID string) (string, error)
	DeleteCSRFToken(ctx context.Context, sessionID string) error
	
	// OAuth2 state
	SaveOAuth2State(ctx context.Context, state, data string, expiresAt time.Time) error
	GetOAuth2State(ctx context.Context, state string) (string, error)
	DeleteOAuth2State(ctx context.Context, state string) error
	
	// Email verification
	SaveEmailVerification(ctx context.Context, verification *domain.EmailVerification) error
	GetEmailVerification(ctx context.Context, token string) (*domain.EmailVerification, error)
	MarkEmailVerified(ctx context.Context, token string) error
	
	// Password reset
	SavePasswordReset(ctx context.Context, reset *domain.PasswordReset) error
	GetPasswordReset(ctx context.Context, token string) (*domain.PasswordReset, error)
	MarkPasswordResetUsed(ctx context.Context, token string) error
}

// RateLimitRepository defines the interface for rate limiting operations
type RateLimitRepository interface {
	// Check and increment counter
	CheckAndIncrement(ctx context.Context, key string, limit int, window time.Duration) (allowed bool, remaining int, resetAt time.Time, err error)
	
	// Reset counter
	Reset(ctx context.Context, key string) error
	
	// Get current count
	GetCount(ctx context.Context, key string) (int, error)
}