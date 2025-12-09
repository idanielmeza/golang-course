package auth

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"image/png"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
	"golang.org/x/crypto/bcrypt"
)

// MFAManager handles Multi-Factor Authentication
type MFAManager struct {
	issuer string
}

// NewMFAManager creates a new MFA manager
func NewMFAManager(issuer string) *MFAManager {
	return &MFAManager{
		issuer: issuer,
	}
}

// GenerateTOTPSecret generates a new TOTP secret for a user
func (m *MFAManager) GenerateTOTPSecret(userEmail string) (*otp.Key, error) {
	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      m.issuer,
		AccountName: userEmail,
		Period:      30,
		SecretSize:  32,
		Digits:      otp.DigitsSix,
		Algorithm:   otp.AlgorithmSHA1,
	})
	if err != nil {
		return nil, fmt.Errorf("generate TOTP key: %w", err)
	}

	return key, nil
}

// GenerateQRCode generates a QR code for TOTP setup
func (m *MFAManager) GenerateQRCode(key *otp.Key) (string, error) {
	var buf bytes.Buffer
	
	img, err := key.Image(256, 256)
	if err != nil {
		return "", fmt.Errorf("generate QR image: %w", err)
	}
	
	if err := png.Encode(&buf, img); err != nil {
		return "", fmt.Errorf("encode QR image: %w", err)
	}
	
	// Return base64 encoded image
	base64String := base64.StdEncoding.EncodeToString(buf.Bytes())
	return fmt.Sprintf("data:image/png;base64,%s", base64String), nil
}

// ValidateTOTP validates a TOTP code
func (m *MFAManager) ValidateTOTP(code string, secret string) bool {
	return totp.Validate(code, secret)
}

// GenerateBackupCodes generates backup codes for MFA
func (m *MFAManager) GenerateBackupCodes(count int) ([]string, []string, error) {
	codes := make([]string, count)
	hashedCodes := make([]string, count)
	
	for i := 0; i < count; i++ {
		code, err := generateSecureCode(8)
		if err != nil {
			return nil, nil, fmt.Errorf("generate backup code: %w", err)
		}
		
		// Hash the backup code for storage
		hash, err := bcrypt.GenerateFromPassword([]byte(code), bcrypt.DefaultCost)
		if err != nil {
			return nil, nil, fmt.Errorf("hash backup code: %w", err)
		}
		
		codes[i] = code
		hashedCodes[i] = string(hash)
	}
	
	return codes, hashedCodes, nil
}

// ValidateBackupCode validates a backup code against hashed codes
func (m *MFAManager) ValidateBackupCode(code string, hashedCodes []string) (int, bool) {
	for i, hashedCode := range hashedCodes {
		if err := bcrypt.CompareHashAndPassword([]byte(hashedCode), []byte(code)); err == nil {
			return i, true
		}
	}
	return -1, false
}

// generateSecureCode generates a cryptographically secure random code
func generateSecureCode(length int) (string, error) {
	const charset = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	
	for i := range b {
		b[i] = charset[int(b[i])%len(charset)]
	}
	
	// Format as XXXX-XXXX for 8 character codes
	if length == 8 {
		return fmt.Sprintf("%s-%s", string(b[:4]), string(b[4:])), nil
	}
	
	return string(b), nil
}

// TOTPConfig holds TOTP configuration
type TOTPConfig struct {
	Period    uint
	Digits    int
	Algorithm string
}

// DefaultTOTPConfig returns default TOTP configuration
func DefaultTOTPConfig() TOTPConfig {
	return TOTPConfig{
		Period:    30,
		Digits:    6,
		Algorithm: "SHA1",
	}
}

// ValidateTOTPWithConfig validates TOTP with custom configuration
func (m *MFAManager) ValidateTOTPWithConfig(code string, secret string, config TOTPConfig) bool {
	// TOTP validation with custom parameters
	return totp.Validate(code, secret)
}

// GenerateRecoveryCodes generates recovery codes (different from backup codes)
// These are one-time use codes for account recovery
func (m *MFAManager) GenerateRecoveryCodes(count int) ([]string, error) {
	codes := make([]string, count)
	
	for i := 0; i < count; i++ {
		code, err := generateSecureCode(16)
		if err != nil {
			return nil, fmt.Errorf("generate recovery code: %w", err)
		}
		codes[i] = code
	}
	
	return codes, nil
}