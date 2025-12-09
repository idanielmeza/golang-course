package auth

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// Claims represents JWT claims
type Claims struct {
	UserID     string   `json:"user_id"`
	Email      string   `json:"email"`
	Username   string   `json:"username"`
	SessionID  string   `json:"session_id"`
	TokenType  string   `json:"token_type"`
	MFAEnabled bool     `json:"mfa_enabled"`
	MFAVerified bool    `json:"mfa_verified"`
	jwt.RegisteredClaims
}

// TokenType represents the type of token
type TokenType string

const (
	TokenTypeAccess  TokenType = "access"
	TokenTypeRefresh TokenType = "refresh"
	TokenTypeMFA     TokenType = "mfa"
)

// JWTManager handles JWT operations
type JWTManager struct {
	secretKey            []byte
	issuer               string
	accessTokenDuration  time.Duration
	refreshTokenDuration time.Duration
	mfaTokenDuration     time.Duration
}

// NewJWTManager creates a new JWT manager
func NewJWTManager(secretKey, issuer string, accessDuration, refreshDuration time.Duration) *JWTManager {
	return &JWTManager{
		secretKey:            []byte(secretKey),
		issuer:               issuer,
		accessTokenDuration:  accessDuration,
		refreshTokenDuration: refreshDuration,
		mfaTokenDuration:     5 * time.Minute, // MFA tokens are short-lived
	}
}

// GenerateTokenPair generates access and refresh tokens
func (j *JWTManager) GenerateTokenPair(userID, email, username, sessionID string, mfaEnabled, mfaVerified bool) (string, string, int64, error) {
	now := time.Now()

	// Generate access token
	accessClaims := Claims{
		UserID:      userID,
		Email:       email,
		Username:    username,
		SessionID:   sessionID,
		TokenType:   string(TokenTypeAccess),
		MFAEnabled:  mfaEnabled,
		MFAVerified: mfaVerified,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    j.issuer,
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(j.accessTokenDuration)),
			NotBefore: jwt.NewNumericDate(now),
			ID:        uuid.New().String(),
		},
	}

	accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	accessTokenString, err := accessToken.SignedString(j.secretKey)
	if err != nil {
		return "", "", 0, fmt.Errorf("generate access token: %w", err)
	}

	// Generate refresh token
	refreshClaims := Claims{
		UserID:    userID,
		SessionID: sessionID,
		TokenType: string(TokenTypeRefresh),
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    j.issuer,
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(j.refreshTokenDuration)),
			NotBefore: jwt.NewNumericDate(now),
			ID:        sessionID, // Use session ID as token ID for easy revocation
		},
	}

	refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	refreshTokenString, err := refreshToken.SignedString(j.secretKey)
	if err != nil {
		return "", "", 0, fmt.Errorf("generate refresh token: %w", err)
	}

	expiresIn := int64(j.accessTokenDuration.Seconds())
	return accessTokenString, refreshTokenString, expiresIn, nil
}

// GenerateMFAToken generates a temporary token for MFA verification
func (j *JWTManager) GenerateMFAToken(userID, email, username string) (string, error) {
	now := time.Now()

	claims := Claims{
		UserID:      userID,
		Email:       email,
		Username:    username,
		TokenType:   string(TokenTypeMFA),
		MFAEnabled:  true,
		MFAVerified: false,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    j.issuer,
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(j.mfaTokenDuration)),
			NotBefore: jwt.NewNumericDate(now),
			ID:        uuid.New().String(),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(j.secretKey)
}

// ValidateToken validates and parses a token
func (j *JWTManager) ValidateToken(tokenString string, expectedType TokenType) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		// Verify signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return j.secretKey, nil
	})

	if err != nil {
		return nil, fmt.Errorf("parse token: %w", err)
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token claims")
	}

	// Verify issuer
	if claims.Issuer != j.issuer {
		return nil, fmt.Errorf("invalid issuer")
	}

	// Verify token type
	if claims.TokenType != string(expectedType) {
		return nil, fmt.Errorf("invalid token type: expected %s, got %s", expectedType, claims.TokenType)
	}

	// Additional validation for access tokens
	if expectedType == TokenTypeAccess && claims.MFAEnabled && !claims.MFAVerified {
		return nil, fmt.Errorf("MFA verification required")
	}

	return claims, nil
}

// ExtractTokenFromHeader extracts token from Authorization header
func ExtractTokenFromHeader(authHeader string) (string, error) {
	if authHeader == "" {
		return "", fmt.Errorf("authorization header is missing")
	}

	// Expected format: "Bearer <token>"
	const bearerPrefix = "Bearer "
	if len(authHeader) < len(bearerPrefix) || authHeader[:len(bearerPrefix)] != bearerPrefix {
		return "", fmt.Errorf("invalid authorization header format")
	}

	return authHeader[len(bearerPrefix):], nil
}

// GetTokenExpirationTime returns the expiration time of a token
func (j *JWTManager) GetTokenExpirationTime(tokenString string) (time.Time, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return j.secretKey, nil
	})

	if err != nil {
		return time.Time{}, err
	}

	claims, ok := token.Claims.(*Claims)
	if !ok {
		return time.Time{}, fmt.Errorf("invalid token claims")
	}

	return claims.ExpiresAt.Time, nil
}