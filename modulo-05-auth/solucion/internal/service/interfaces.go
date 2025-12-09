package service

import (
	"context"
	"auth-system/internal/domain"
)

// EmailService defines the interface for email operations
type EmailService interface {
	SendVerificationEmail(ctx context.Context, user *domain.User, token string) error
	SendPasswordResetEmail(ctx context.Context, user *domain.User, token string) error
	SendSecurityAlert(ctx context.Context, user *domain.User, alert string) error
	SendNewDeviceAlert(ctx context.Context, user *domain.User, device *domain.DeviceInfo) error
	SendMFAEnabledNotification(ctx context.Context, user *domain.User) error
}

// SMSService defines the interface for SMS operations
type SMSService interface {
	SendVerificationCode(ctx context.Context, phoneNumber string, code string) error
	SendSecurityAlert(ctx context.Context, phoneNumber string, message string) error
}

// LocationService defines the interface for location operations
type LocationService interface {
	GetLocationFromIP(ctx context.Context, ip string) (*domain.LocationInfo, error)
	IsKnownLocation(ctx context.Context, userID string, location *domain.LocationInfo) bool
}

// SecurityService defines the interface for security operations
type SecurityService interface {
	CheckPasswordBreach(ctx context.Context, password string) (bool, error)
	GenerateSecureToken(length int) (string, error)
	GenerateCSRFToken(sessionID string) (string, error)
	ValidateCSRFToken(sessionID, token string) error
}