package domain

import (
	"time"
)

// Session represents an active user session
type Session struct {
	ID           string    `json:"id" db:"id"`
	UserID       string    `json:"user_id" db:"user_id"`
	RefreshToken string    `json:"-" db:"refresh_token"`
	Device       string    `json:"device" db:"device"`
	OS           string    `json:"os" db:"os"`
	Browser      string    `json:"browser" db:"browser"`
	IP           string    `json:"ip" db:"ip"`
	Location     string    `json:"location" db:"location"`
	Country      string    `json:"country" db:"country"`
	City         string    `json:"city" db:"city"`
	LastActivity time.Time `json:"last_activity" db:"last_activity"`
	ExpiresAt    time.Time `json:"expires_at" db:"expires_at"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	IsCurrent    bool      `json:"is_current" db:"-"`
}

// DeviceInfo contains parsed device information
type DeviceInfo struct {
	Device    string
	OS        string
	Browser   string
	IP        string
	UserAgent string
}

// LocationInfo contains geolocation information
type LocationInfo struct {
	IP          string  `json:"ip"`
	Country     string  `json:"country"`
	CountryCode string  `json:"country_code"`
	Region      string  `json:"region"`
	City        string  `json:"city"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
	Timezone    string  `json:"timezone"`
}

// SessionActivity represents session activity for analytics
type SessionActivity struct {
	SessionID  string    `db:"session_id"`
	UserID     string    `db:"user_id"`
	Action     string    `db:"action"`
	Resource   string    `db:"resource"`
	IP         string    `db:"ip"`
	UserAgent  string    `db:"user_agent"`
	CreatedAt  time.Time `db:"created_at"`
}