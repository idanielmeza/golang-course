package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config holds all configuration for the application
type Config struct {
	Server     ServerConfig
	Database   DatabaseConfig
	Redis      RedisConfig
	JWT        JWTConfig
	OAuth2     OAuth2Config
	Email      EmailConfig
	SMS        SMSConfig
	Security   SecurityConfig
	RateLimit  RateLimitConfig
	Frontend   FrontendConfig
}

// ServerConfig holds server configuration
type ServerConfig struct {
	Port        string
	Environment string
}

// DatabaseConfig holds database configuration
type DatabaseConfig struct {
	URL             string
	MaxConnections  int
	MaxIdleConns    int
	MaxLifetime     time.Duration
}

// RedisConfig holds Redis configuration
type RedisConfig struct {
	URL         string
	MaxRetries  int
	PoolSize    int
}

// JWTConfig holds JWT configuration
type JWTConfig struct {
	Secret               string
	Issuer               string
	AccessTokenDuration  time.Duration
	RefreshTokenDuration time.Duration
}

// OAuth2Config holds OAuth2 provider configurations
type OAuth2Config struct {
	Google GoogleOAuth2Config
	GitHub GitHubOAuth2Config
}

// GoogleOAuth2Config holds Google OAuth2 configuration
type GoogleOAuth2Config struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
}

// GitHubOAuth2Config holds GitHub OAuth2 configuration
type GitHubOAuth2Config struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
}

// EmailConfig holds email configuration
type EmailConfig struct {
	SMTPHost string
	SMTPPort int
	SMTPUser string
	SMTPPass string
	FromEmail string
	FromName  string
}

// SMSConfig holds SMS configuration
type SMSConfig struct {
	TwilioAccountSID string
	TwilioAuthToken  string
	TwilioFromNumber string
}

// SecurityConfig holds security configuration
type SecurityConfig struct {
	BcryptCost           int
	MFAIssuer            string
	SessionMaxConcurrent int
	CSRFTokenLength      int
	PasswordMinLength    int
	PasswordHistory      int
	AccountLockDuration  time.Duration
	MaxFailedAttempts    int
}

// RateLimitConfig holds rate limiting configuration
type RateLimitConfig struct {
	LoginAttempts      int
	LoginWindow        time.Duration
	RegisterAttempts   int
	RegisterWindow     time.Duration
	PasswordResetAttempts int
	PasswordResetWindow   time.Duration
	APIRequestsPerHour    int
	MFAVerifyAttempts     int
	MFAVerifyWindow       time.Duration
}

// FrontendConfig holds frontend configuration
type FrontendConfig struct {
	URL            string
	AllowedOrigins []string
}

// Load loads configuration from environment variables
func Load() (*Config, error) {
	// Load .env file if it exists
	if err := godotenv.Load(); err != nil {
		// It's okay if .env doesn't exist in production
		if !os.IsNotExist(err) {
			return nil, fmt.Errorf("error loading .env file: %w", err)
		}
	}

	config := &Config{
		Server: ServerConfig{
			Port:        getEnv("PORT", "8080"),
			Environment: getEnv("ENV", "development"),
		},
		Database: DatabaseConfig{
			URL:            getEnv("DATABASE_URL", ""),
			MaxConnections: getIntEnv("DB_MAX_CONNECTIONS", 25),
			MaxIdleConns:   getIntEnv("DB_MAX_IDLE_CONNS", 5),
			MaxLifetime:    getDurationEnv("DB_MAX_LIFETIME", 5*time.Minute),
		},
		Redis: RedisConfig{
			URL:        getEnv("REDIS_URL", "redis://localhost:6379/0"),
			MaxRetries: getIntEnv("REDIS_MAX_RETRIES", 3),
			PoolSize:   getIntEnv("REDIS_POOL_SIZE", 10),
		},
		JWT: JWTConfig{
			Secret:               getEnv("JWT_SECRET", ""),
			Issuer:               getEnv("JWT_ISSUER", "auth-system"),
			AccessTokenDuration:  getDurationEnv("ACCESS_TOKEN_DURATION", 15*time.Minute),
			RefreshTokenDuration: getDurationEnv("REFRESH_TOKEN_DURATION", 7*24*time.Hour),
		},
		OAuth2: OAuth2Config{
			Google: GoogleOAuth2Config{
				ClientID:     getEnv("GOOGLE_CLIENT_ID", ""),
				ClientSecret: getEnv("GOOGLE_CLIENT_SECRET", ""),
				RedirectURL:  getEnv("GOOGLE_REDIRECT_URL", "http://localhost:8080/auth/oauth/google/callback"),
			},
			GitHub: GitHubOAuth2Config{
				ClientID:     getEnv("GITHUB_CLIENT_ID", ""),
				ClientSecret: getEnv("GITHUB_CLIENT_SECRET", ""),
				RedirectURL:  getEnv("GITHUB_REDIRECT_URL", "http://localhost:8080/auth/oauth/github/callback"),
			},
		},
		Email: EmailConfig{
			SMTPHost:  getEnv("SMTP_HOST", "smtp.gmail.com"),
			SMTPPort:  getIntEnv("SMTP_PORT", 587),
			SMTPUser:  getEnv("SMTP_USER", ""),
			SMTPPass:  getEnv("SMTP_PASS", ""),
			FromEmail: getEnv("EMAIL_FROM", "noreply@example.com"),
			FromName:  getEnv("EMAIL_FROM_NAME", "Auth System"),
		},
		SMS: SMSConfig{
			TwilioAccountSID: getEnv("TWILIO_ACCOUNT_SID", ""),
			TwilioAuthToken:  getEnv("TWILIO_AUTH_TOKEN", ""),
			TwilioFromNumber: getEnv("TWILIO_FROM_NUMBER", ""),
		},
		Security: SecurityConfig{
			BcryptCost:           getIntEnv("BCRYPT_COST", 14),
			MFAIssuer:            getEnv("MFA_ISSUER", "AuthSystem"),
			SessionMaxConcurrent: getIntEnv("SESSION_MAX_CONCURRENT", 5),
			CSRFTokenLength:      getIntEnv("CSRF_TOKEN_LENGTH", 32),
			PasswordMinLength:    getIntEnv("PASSWORD_MIN_LENGTH", 12),
			PasswordHistory:      getIntEnv("PASSWORD_HISTORY", 5),
			AccountLockDuration:  getDurationEnv("ACCOUNT_LOCK_DURATION", 30*time.Minute),
			MaxFailedAttempts:    getIntEnv("MAX_FAILED_ATTEMPTS", 5),
		},
		RateLimit: RateLimitConfig{
			LoginAttempts:         getIntEnv("RATE_LIMIT_LOGIN_ATTEMPTS", 5),
			LoginWindow:           getDurationEnv("RATE_LIMIT_LOGIN_WINDOW", 15*time.Minute),
			RegisterAttempts:      getIntEnv("RATE_LIMIT_REGISTER_ATTEMPTS", 3),
			RegisterWindow:        getDurationEnv("RATE_LIMIT_REGISTER_WINDOW", time.Hour),
			PasswordResetAttempts: getIntEnv("RATE_LIMIT_PASSWORD_RESET_ATTEMPTS", 3),
			PasswordResetWindow:   getDurationEnv("RATE_LIMIT_PASSWORD_RESET_WINDOW", time.Hour),
			APIRequestsPerHour:    getIntEnv("RATE_LIMIT_API_REQUESTS_PER_HOUR", 1000),
			MFAVerifyAttempts:     getIntEnv("RATE_LIMIT_MFA_VERIFY_ATTEMPTS", 10),
			MFAVerifyWindow:       getDurationEnv("RATE_LIMIT_MFA_VERIFY_WINDOW", 5*time.Minute),
		},
		Frontend: FrontendConfig{
			URL:            getEnv("FRONTEND_URL", "http://localhost:3000"),
			AllowedOrigins: getSliceEnv("ALLOWED_ORIGINS", []string{"http://localhost:3000", "http://localhost:8080"}),
		},
	}

	// Validate required configuration
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return config, nil
}

// Validate checks if all required configuration is set
func (c *Config) Validate() error {
	if c.JWT.Secret == "" {
		return fmt.Errorf("JWT_SECRET is required")
	}

	if c.Database.URL == "" {
		return fmt.Errorf("DATABASE_URL is required")
	}

	if c.Server.Environment == "production" {
		if c.OAuth2.Google.ClientID == "" || c.OAuth2.Google.ClientSecret == "" {
			return fmt.Errorf("Google OAuth2 configuration is required in production")
		}

		if c.Email.SMTPUser == "" || c.Email.SMTPPass == "" {
			return fmt.Errorf("Email configuration is required in production")
		}
	}

	return nil
}

// Helper functions

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getIntEnv(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}

func getDurationEnv(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}

func getSliceEnv(key string, defaultValue []string) []string {
	if value := os.Getenv(key); value != "" {
		return strings.Split(value, ",")
	}
	return defaultValue
}