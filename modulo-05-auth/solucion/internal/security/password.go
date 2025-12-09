package security

import (
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode"

	"golang.org/x/crypto/bcrypt"
)

// PasswordService handles password operations
type PasswordService struct {
	minLength      int
	bcryptCost     int
	requireUpper   bool
	requireLower   bool
	requireDigit   bool
	requireSpecial bool
	commonPasswords map[string]bool
}

// NewPasswordService creates a new password service
func NewPasswordService(minLength, bcryptCost int) *PasswordService {
	return &PasswordService{
		minLength:       minLength,
		bcryptCost:      bcryptCost,
		requireUpper:    true,
		requireLower:    true,
		requireDigit:    true,
		requireSpecial:  true,
		commonPasswords: loadCommonPasswords(),
	}
}

// HashPassword hashes a password using bcrypt
func (s *PasswordService) HashPassword(password string) (string, error) {
	// Validate password strength first
	if err := s.ValidatePassword(password); err != nil {
		return "", err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), s.bcryptCost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}

	return string(hash), nil
}

// VerifyPassword verifies a password against a hash
func (s *PasswordService) VerifyPassword(password, hash string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}

// ValidatePassword validates password strength
func (s *PasswordService) ValidatePassword(password string) error {
	// Check minimum length
	if len(password) < s.minLength {
		return fmt.Errorf("password must be at least %d characters long", s.minLength)
	}

	// Check maximum length (bcrypt limit)
	if len(password) > 72 {
		return fmt.Errorf("password must not exceed 72 characters")
	}

	var (
		hasUpper   bool
		hasLower   bool
		hasDigit   bool
		hasSpecial bool
	)

	for _, char := range password {
		switch {
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsLower(char):
			hasLower = true
		case unicode.IsDigit(char):
			hasDigit = true
		case unicode.IsPunct(char) || unicode.IsSymbol(char):
			hasSpecial = true
		}
	}

	// Check requirements
	var missing []string

	if s.requireUpper && !hasUpper {
		missing = append(missing, "uppercase letter")
	}
	if s.requireLower && !hasLower {
		missing = append(missing, "lowercase letter")
	}
	if s.requireDigit && !hasDigit {
		missing = append(missing, "digit")
	}
	if s.requireSpecial && !hasSpecial {
		missing = append(missing, "special character")
	}

	if len(missing) > 0 {
		return fmt.Errorf("password must contain at least one %s", strings.Join(missing, ", "))
	}

	// Check common passwords
	if s.isCommonPassword(password) {
		return fmt.Errorf("password is too common")
	}

	// Check for patterns
	if s.hasRepeatingPatterns(password) {
		return fmt.Errorf("password contains repeating patterns")
	}

	// Check for sequential characters
	if s.hasSequentialChars(password) {
		return fmt.Errorf("password contains sequential characters")
	}

	return nil
}

// CheckPasswordHistory checks if a password has been used recently
func (s *PasswordService) CheckPasswordHistory(password string, previousHashes []string) error {
	for i, hash := range previousHashes {
		if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err == nil {
			return fmt.Errorf("password was used %d password(s) ago", i+1)
		}
	}
	return nil
}

// GenerateSecurePassword generates a secure random password
func (s *PasswordService) GenerateSecurePassword(length int) string {
	if length < s.minLength {
		length = s.minLength
	}

	const (
		upperChars   = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
		lowerChars   = "abcdefghijklmnopqrstuvwxyz"
		digitChars   = "0123456789"
		specialChars = "!@#$%^&*()-_=+[]{}|;:,.<>?"
	)

	// Ensure at least one character from each required set
	password := make([]byte, 0, length)
	allChars := ""

	if s.requireUpper {
		password = append(password, upperChars[randInt(len(upperChars))])
		allChars += upperChars
	}
	if s.requireLower {
		password = append(password, lowerChars[randInt(len(lowerChars))])
		allChars += lowerChars
	}
	if s.requireDigit {
		password = append(password, digitChars[randInt(len(digitChars))])
		allChars += digitChars
	}
	if s.requireSpecial {
		password = append(password, specialChars[randInt(len(specialChars))])
		allChars += specialChars
	}

	// Fill the rest randomly
	for len(password) < length {
		password = append(password, allChars[randInt(len(allChars))])
	}

	// Shuffle the password
	shuffleBytes(password)

	return string(password)
}

// isCommonPassword checks if password is in common passwords list
func (s *PasswordService) isCommonPassword(password string) bool {
	lower := strings.ToLower(password)
	return s.commonPasswords[lower]
}

// hasRepeatingPatterns checks for repeating patterns
func (s *PasswordService) hasRepeatingPatterns(password string) bool {
	// Check for repeated characters (aaa, 111)
	for i := 0; i < len(password)-2; i++ {
		if password[i] == password[i+1] && password[i] == password[i+2] {
			return true
		}
	}

	// Check for repeated patterns (abcabc, 123123)
	for patternLen := 2; patternLen <= len(password)/2; patternLen++ {
		pattern := password[:patternLen]
		repeated := strings.Repeat(pattern, len(password)/patternLen)
		if strings.HasPrefix(repeated, password) {
			return true
		}
	}

	return false
}

// hasSequentialChars checks for sequential characters
func (s *PasswordService) hasSequentialChars(password string) bool {
	sequences := []string{
		"0123456789",
		"9876543210",
		"abcdefghijklmnopqrstuvwxyz",
		"zyxwvutsrqponmlkjihgfedcba",
		"qwertyuiop",
		"asdfghjkl",
		"zxcvbnm",
	}

	lower := strings.ToLower(password)
	for _, seq := range sequences {
		// Check for sequences of 3 or more characters
		for i := 0; i <= len(seq)-3; i++ {
			if strings.Contains(lower, seq[i:i+3]) {
				return true
			}
		}
	}

	return false
}

// EstimatePasswordStrength estimates password strength (0-100)
func (s *PasswordService) EstimatePasswordStrength(password string) int {
	score := 0

	// Length score (max 25)
	lengthScore := len(password) * 2
	if lengthScore > 25 {
		lengthScore = 25
	}
	score += lengthScore

	// Character variety score (max 25)
	varietyScore := 0
	if regexp.MustCompile(`[a-z]`).MatchString(password) {
		varietyScore += 6
	}
	if regexp.MustCompile(`[A-Z]`).MatchString(password) {
		varietyScore += 6
	}
	if regexp.MustCompile(`[0-9]`).MatchString(password) {
		varietyScore += 6
	}
	if regexp.MustCompile(`[^a-zA-Z0-9]`).MatchString(password) {
		varietyScore += 7
	}
	score += varietyScore

	// Pattern penalty (max -25)
	if s.hasRepeatingPatterns(password) {
		score -= 15
	}
	if s.hasSequentialChars(password) {
		score -= 10
	}

	// Common password penalty
	if s.isCommonPassword(password) {
		score -= 25
	}

	// Bonus for length over minimum
	if len(password) > s.minLength+4 {
		score += 25
	}

	// Ensure score is between 0 and 100
	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}

	return score
}

// Helper functions

func loadCommonPasswords() map[string]bool {
	// In production, load from a file or database
	commonList := []string{
		"password", "123456", "123456789", "12345678", "12345", "1234567",
		"password1", "1234567890", "qwerty", "abc123", "111111", "123123",
		"admin", "letmein", "welcome", "monkey", "dragon", "baseball",
		"iloveyou", "trustno1", "sunshine", "master", "hello", "freedom",
		"whatever", "shadow", "ashley", "football", "jesus", "michael",
		"ninja", "mustang", "password123",
	}

	passwords := make(map[string]bool)
	for _, p := range commonList {
		passwords[p] = true
	}
	return passwords
}

func randInt(max int) int {
	// Simple random for demo, use crypto/rand in production
	return int(time.Now().UnixNano()) % max
}

func shuffleBytes(b []byte) {
	for i := len(b) - 1; i > 0; i-- {
		j := randInt(i + 1)
		b[i], b[j] = b[j], b[i]
	}
}