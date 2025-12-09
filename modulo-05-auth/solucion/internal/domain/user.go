package domain

import (
	"database/sql/driver"
	"encoding/json"
	"time"
)

// User represents a system user
type User struct {
	ID             string         `json:"id" db:"id"`
	Email          string         `json:"email" db:"email"`
	Username       string         `json:"username" db:"username"`
	PasswordHash   string         `json:"-" db:"password_hash"`
	EmailVerified  bool           `json:"email_verified" db:"email_verified"`
	PhoneNumber    *string        `json:"phone_number,omitempty" db:"phone_number"`
	PhoneVerified  bool           `json:"phone_verified" db:"phone_verified"`
	MFAEnabled     bool           `json:"mfa_enabled" db:"mfa_enabled"`
	MFASecret      *string        `json:"-" db:"mfa_secret"`
	BackupCodes    BackupCodeList `json:"-" db:"backup_codes"`
	ProfilePicture *string        `json:"profile_picture,omitempty" db:"profile_picture"`
	LastLoginAt    *time.Time     `json:"last_login_at,omitempty" db:"last_login_at"`
	LastLoginIP    *string        `json:"-" db:"last_login_ip"`
	FailedAttempts int            `json:"-" db:"failed_attempts"`
	LockedUntil    *time.Time     `json:"-" db:"locked_until"`
	CreatedAt      time.Time      `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at" db:"updated_at"`
}

// BackupCodeList handles JSON array storage in database
type BackupCodeList []string

// Value implements driver.Valuer interface
func (b BackupCodeList) Value() (driver.Value, error) {
	if b == nil {
		return nil, nil
	}
	return json.Marshal(b)
}

// Scan implements sql.Scanner interface
func (b *BackupCodeList) Scan(value interface{}) error {
	if value == nil {
		*b = nil
		return nil
	}
	
	bytes, ok := value.([]byte)
	if !ok {
		return json.Unmarshal([]byte(value.(string)), b)
	}
	
	return json.Unmarshal(bytes, b)
}

// OAuth2Account represents a linked OAuth2 account
type OAuth2Account struct {
	ID           string    `json:"id" db:"id"`
	UserID       string    `json:"user_id" db:"user_id"`
	Provider     string    `json:"provider" db:"provider"`
	ProviderID   string    `json:"provider_id" db:"provider_id"`
	Email        string    `json:"email" db:"email"`
	AccessToken  string    `json:"-" db:"access_token"`
	RefreshToken *string   `json:"-" db:"refresh_token"`
	ExpiresAt    *time.Time `json:"-" db:"expires_at"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

// PasswordReset represents a password reset request
type PasswordReset struct {
	ID        string    `db:"id"`
	UserID    string    `db:"user_id"`
	Token     string    `db:"token"`
	ExpiresAt time.Time `db:"expires_at"`
	UsedAt    *time.Time `db:"used_at"`
	CreatedAt time.Time `db:"created_at"`
}

// EmailVerification represents an email verification request
type EmailVerification struct {
	ID        string    `db:"id"`
	UserID    string    `db:"user_id"`
	Email     string    `db:"email"`
	Token     string    `db:"token"`
	ExpiresAt time.Time `db:"expires_at"`
	VerifiedAt *time.Time `db:"verified_at"`
	CreatedAt time.Time `db:"created_at"`
}

// RegisterRequest represents user registration data
type RegisterRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Username string `json:"username" validate:"required,min=3,max=30,alphanum"`
	Password string `json:"password" validate:"required,min=12,password"`
}

// LoginRequest represents login credentials
type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
	MFACode  string `json:"mfa_code,omitempty"`
}

// OAuth2LoginRequest represents OAuth2 login data
type OAuth2LoginRequest struct {
	Provider string `json:"provider" validate:"required,oneof=google github"`
	Code     string `json:"code" validate:"required"`
	State    string `json:"state" validate:"required"`
}

// ChangePasswordRequest represents password change data
type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" validate:"required"`
	NewPassword string `json:"new_password" validate:"required,min=12,password,nefield=OldPassword"`
}

// ResetPasswordRequest represents password reset data
type ResetPasswordRequest struct {
	Token       string `json:"token" validate:"required"`
	NewPassword string `json:"new_password" validate:"required,min=12,password"`
}

// UpdateProfileRequest represents profile update data
type UpdateProfileRequest struct {
	Username       *string `json:"username,omitempty" validate:"omitempty,min=3,max=30,alphanum"`
	PhoneNumber    *string `json:"phone_number,omitempty" validate:"omitempty,e164"`
	ProfilePicture *string `json:"profile_picture,omitempty" validate:"omitempty,url"`
}

// MFASetupResponse represents MFA setup information
type MFASetupResponse struct {
	Secret      string   `json:"secret"`
	QRCode      string   `json:"qr_code"`
	BackupCodes []string `json:"backup_codes"`
}

// AuthResponse represents authentication response
type AuthResponse struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	TokenType    string    `json:"token_type"`
	ExpiresIn    int       `json:"expires_in"`
	User         *User     `json:"user"`
	RequiresMFA  bool      `json:"requires_mfa"`
	SessionID    string    `json:"session_id"`
}