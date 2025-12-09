package domain

import (
	"database/sql/driver"
	"encoding/json"
	"time"
)

// AuditLog represents a security audit log entry
type AuditLog struct {
	ID        string         `json:"id" db:"id"`
	UserID    string         `json:"user_id" db:"user_id"`
	Action    AuditAction    `json:"action" db:"action"`
	Resource  string         `json:"resource" db:"resource"`
	Result    AuditResult    `json:"result" db:"result"`
	IP        string         `json:"ip" db:"ip"`
	UserAgent string         `json:"user_agent" db:"user_agent"`
	Details   AuditDetails   `json:"details" db:"details"`
	CreatedAt time.Time      `json:"created_at" db:"created_at"`
}

// AuditAction represents the type of action performed
type AuditAction string

const (
	ActionLogin                AuditAction = "login"
	ActionLogout               AuditAction = "logout"
	ActionRegister             AuditAction = "register"
	ActionPasswordChange       AuditAction = "password_change"
	ActionPasswordReset        AuditAction = "password_reset"
	ActionMFAEnable            AuditAction = "mfa_enable"
	ActionMFADisable           AuditAction = "mfa_disable"
	ActionProfileUpdate        AuditAction = "profile_update"
	ActionEmailVerification    AuditAction = "email_verification"
	ActionOAuth2Link           AuditAction = "oauth2_link"
	ActionOAuth2Unlink         AuditAction = "oauth2_unlink"
	ActionSessionRevoke        AuditAction = "session_revoke"
	ActionAccountDelete        AuditAction = "account_delete"
	ActionSuspiciousActivity   AuditAction = "suspicious_activity"
	ActionFailedLogin          AuditAction = "failed_login"
	ActionAccountLocked        AuditAction = "account_locked"
	ActionAccountUnlocked      AuditAction = "account_unlocked"
)

// AuditResult represents the result of an action
type AuditResult string

const (
	ResultSuccess AuditResult = "success"
	ResultFailure AuditResult = "failure"
	ResultBlocked AuditResult = "blocked"
)

// AuditDetails stores additional audit information
type AuditDetails map[string]interface{}

// Value implements driver.Valuer interface
func (a AuditDetails) Value() (driver.Value, error) {
	if a == nil {
		return nil, nil
	}
	return json.Marshal(a)
}

// Scan implements sql.Scanner interface
func (a *AuditDetails) Scan(value interface{}) error {
	if value == nil {
		*a = nil
		return nil
	}
	
	bytes, ok := value.([]byte)
	if !ok {
		return json.Unmarshal([]byte(value.(string)), a)
	}
	
	return json.Unmarshal(bytes, a)
}

// SecurityEvent represents a security-related event
type SecurityEvent struct {
	Type        SecurityEventType
	UserID      string
	IP          string
	UserAgent   string
	Details     map[string]interface{}
	Severity    SecuritySeverity
	Timestamp   time.Time
}

// SecurityEventType defines types of security events
type SecurityEventType string

const (
	EventNewLocation          SecurityEventType = "new_location"
	EventNewDevice            SecurityEventType = "new_device"
	EventMultipleFailedLogins SecurityEventType = "multiple_failed_logins"
	EventPasswordChanged      SecurityEventType = "password_changed"
	EventMFAChanged           SecurityEventType = "mfa_changed"
	EventSuspiciousActivity   SecurityEventType = "suspicious_activity"
	EventAccountCompromised   SecurityEventType = "account_compromised"
)

// SecuritySeverity defines severity levels
type SecuritySeverity string

const (
	SeverityInfo     SecuritySeverity = "info"
	SeverityWarning  SecuritySeverity = "warning"
	SeverityCritical SecuritySeverity = "critical"
)

// LoginAttempt tracks login attempts
type LoginAttempt struct {
	ID        string    `db:"id"`
	Email     string    `db:"email"`
	IP        string    `db:"ip"`
	UserAgent string    `db:"user_agent"`
	Success   bool      `db:"success"`
	Reason    string    `db:"reason"`
	CreatedAt time.Time `db:"created_at"`
}