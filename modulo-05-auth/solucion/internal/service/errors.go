package service

import "errors"

// Service errors
var (
	// Authentication errors
	ErrInvalidCredentials    = errors.New("invalid email or password")
	ErrInvalidToken          = errors.New("invalid token")
	ErrTokenExpired          = errors.New("token expired")
	ErrSessionNotFound       = errors.New("session not found")
	ErrSessionExpired        = errors.New("session expired")
	ErrInvalidMFACode        = errors.New("invalid MFA code")
	
	// User errors
	ErrUserNotFound          = errors.New("user not found")
	ErrEmailAlreadyExists    = errors.New("email already exists")
	ErrUsernameAlreadyExists = errors.New("username already exists")
	ErrEmailNotVerified      = errors.New("email not verified")
	ErrAccountLocked         = errors.New("account is locked")
	
	// Password errors
	ErrInvalidOldPassword    = errors.New("invalid old password")
	ErrPasswordUsedRecently  = errors.New("password was used recently")
	ErrPasswordTooWeak       = errors.New("password does not meet requirements")
	
	// OAuth2 errors
	ErrInvalidOAuth2State    = errors.New("invalid OAuth2 state")
	ErrOAuth2ProviderError   = errors.New("OAuth2 provider error")
	ErrOAuth2AccountLinked   = errors.New("OAuth2 account already linked")
	
	// MFA errors
	ErrMFAAlreadyEnabled     = errors.New("MFA already enabled")
	ErrMFANotEnabled         = errors.New("MFA not enabled")
	ErrInvalidMFAToken       = errors.New("invalid MFA token")
	ErrNoBackupCodes         = errors.New("no backup codes remaining")
	
	// General errors
	ErrInvalidRequest        = errors.New("invalid request")
	ErrUnauthorized          = errors.New("unauthorized")
	ErrForbidden             = errors.New("forbidden")
	ErrInternal              = errors.New("internal server error")
)