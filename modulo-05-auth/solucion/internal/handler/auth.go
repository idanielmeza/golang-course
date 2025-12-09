package handler

import (
	"encoding/json"
	"net/http"
	"strings"
	
	"auth-system/internal/auth"
	"auth-system/internal/domain"
	"auth-system/internal/service"
)

// AuthHandler handles authentication endpoints
type AuthHandler struct {
	authService *service.AuthService
	jwtManager  *auth.JWTManager
}

// NewAuthHandler creates a new auth handler
func NewAuthHandler(authService *service.AuthService, jwtManager *auth.JWTManager) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		jwtManager:  jwtManager,
	}
}

// Register handles user registration
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req domain.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid_request", "Invalid request body")
		return
	}

	// Get device info
	deviceInfo := extractDeviceInfo(r)

	// Register user
	user, err := h.authService.Register(r.Context(), &req, deviceInfo)
	if err != nil {
		switch err {
		case service.ErrEmailAlreadyExists:
			respondError(w, http.StatusConflict, "email_exists", "Email already registered")
		case service.ErrUsernameAlreadyExists:
			respondError(w, http.StatusConflict, "username_exists", "Username already taken")
		default:
			if strings.Contains(err.Error(), "password") {
				respondError(w, http.StatusBadRequest, "weak_password", err.Error())
			} else {
				respondError(w, http.StatusInternalServerError, "internal_error", "Failed to register user")
			}
		}
		return
	}

	respondJSON(w, http.StatusCreated, map[string]interface{}{
		"message": "Registration successful. Please check your email to verify your account.",
		"user": map[string]interface{}{
			"id":       user.ID,
			"email":    user.Email,
			"username": user.Username,
		},
	})
}

// Login handles user login
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req domain.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid_request", "Invalid request body")
		return
	}

	// Get device info
	deviceInfo := extractDeviceInfo(r)

	// Attempt login
	authResp, err := h.authService.Login(r.Context(), &req, deviceInfo)
	if err != nil {
		switch err {
		case service.ErrInvalidCredentials:
			respondError(w, http.StatusUnauthorized, "invalid_credentials", "Invalid email or password")
		case service.ErrEmailNotVerified:
			respondError(w, http.StatusForbidden, "email_not_verified", "Please verify your email first")
		case service.ErrAccountLocked:
			respondError(w, http.StatusForbidden, "account_locked", "Account is locked due to multiple failed attempts")
		case service.ErrInvalidMFACode:
			respondError(w, http.StatusUnauthorized, "invalid_mfa", "Invalid MFA code")
		default:
			respondError(w, http.StatusInternalServerError, "internal_error", "Login failed")
		}
		return
	}

	// Set secure cookie for refresh token (optional)
	if !authResp.RequiresMFA {
		setRefreshTokenCookie(w, authResp.RefreshToken)
	}

	respondJSON(w, http.StatusOK, authResp)
}

// VerifyMFA handles MFA verification after initial login
func (h *AuthHandler) VerifyMFA(w http.ResponseWriter, r *http.Request) {
	// Extract MFA token from header
	authHeader := r.Header.Get("Authorization")
	mfaToken, err := auth.ExtractTokenFromHeader(authHeader)
	if err != nil {
		respondError(w, http.StatusUnauthorized, "missing_token", "Missing MFA token")
		return
	}

	// Validate MFA token
	claims, err := h.jwtManager.ValidateToken(mfaToken, auth.TokenTypeMFA)
	if err != nil {
		respondError(w, http.StatusUnauthorized, "invalid_token", "Invalid MFA token")
		return
	}

	var req struct {
		Code string `json:"code"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid_request", "Invalid request body")
		return
	}

	// Complete login with MFA
	loginReq := &domain.LoginRequest{
		Email:   claims.Email,
		MFACode: req.Code,
	}

	deviceInfo := extractDeviceInfo(r)
	authResp, err := h.authService.Login(r.Context(), loginReq, deviceInfo)
	if err != nil {
		if err == service.ErrInvalidMFACode {
			respondError(w, http.StatusUnauthorized, "invalid_mfa", "Invalid MFA code")
		} else {
			respondError(w, http.StatusInternalServerError, "internal_error", "MFA verification failed")
		}
		return
	}

	// Set refresh token cookie
	setRefreshTokenCookie(w, authResp.RefreshToken)

	respondJSON(w, http.StatusOK, authResp)
}

// RefreshToken handles token refresh
func (h *AuthHandler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	// Get refresh token from body or cookie
	var refreshToken string
	
	// Try to get from request body first
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err == nil && req.RefreshToken != "" {
		refreshToken = req.RefreshToken
	} else {
		// Try to get from cookie
		cookie, err := r.Cookie("refresh_token")
		if err != nil {
			respondError(w, http.StatusBadRequest, "missing_token", "Refresh token required")
			return
		}
		refreshToken = cookie.Value
	}

	deviceInfo := extractDeviceInfo(r)
	
	authResp, err := h.authService.RefreshToken(r.Context(), refreshToken, deviceInfo)
	if err != nil {
		switch err {
		case service.ErrInvalidToken:
			respondError(w, http.StatusUnauthorized, "invalid_token", "Invalid refresh token")
		case service.ErrSessionExpired:
			respondError(w, http.StatusUnauthorized, "session_expired", "Session has expired")
		default:
			respondError(w, http.StatusInternalServerError, "internal_error", "Failed to refresh token")
		}
		return
	}

	// Update refresh token cookie
	setRefreshTokenCookie(w, authResp.RefreshToken)

	respondJSON(w, http.StatusOK, authResp)
}

// Logout handles user logout
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	// Get user ID and session ID from context (set by auth middleware)
	userID, ok := r.Context().Value("userID").(string)
	if !ok {
		respondError(w, http.StatusUnauthorized, "unauthorized", "Not authenticated")
		return
	}

	sessionID, ok := r.Context().Value("sessionID").(string)
	if !ok {
		respondError(w, http.StatusUnauthorized, "unauthorized", "Invalid session")
		return
	}

	deviceInfo := extractDeviceInfo(r)

	if err := h.authService.Logout(r.Context(), userID, sessionID, deviceInfo); err != nil {
		respondError(w, http.StatusInternalServerError, "internal_error", "Logout failed")
		return
	}

	// Clear refresh token cookie
	clearRefreshTokenCookie(w)

	respondJSON(w, http.StatusOK, map[string]string{
		"message": "Logged out successfully",
	})
}

// VerifyEmail handles email verification
func (h *AuthHandler) VerifyEmail(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")
	if token == "" {
		respondError(w, http.StatusBadRequest, "missing_token", "Verification token required")
		return
	}

	if err := h.authService.VerifyEmail(r.Context(), token); err != nil {
		respondError(w, http.StatusBadRequest, "invalid_token", "Invalid or expired verification token")
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{
		"message": "Email verified successfully",
	})
}

// ResendVerification handles resending verification email
func (h *AuthHandler) ResendVerification(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid_request", "Invalid request body")
		return
	}

	if err := h.authService.ResendVerificationEmail(r.Context(), req.Email); err != nil {
		if err == service.ErrUserNotFound {
			// Don't reveal if email exists
			respondJSON(w, http.StatusOK, map[string]string{
				"message": "If the email exists, a verification link has been sent",
			})
			return
		}
		respondError(w, http.StatusInternalServerError, "internal_error", "Failed to send verification email")
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{
		"message": "If the email exists, a verification link has been sent",
	})
}

// ForgotPassword handles password reset request
func (h *AuthHandler) ForgotPassword(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid_request", "Invalid request body")
		return
	}

	if err := h.authService.RequestPasswordReset(r.Context(), req.Email); err != nil {
		// Don't reveal if email exists
		respondJSON(w, http.StatusOK, map[string]string{
			"message": "If the email exists, a password reset link has been sent",
		})
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{
		"message": "If the email exists, a password reset link has been sent",
	})
}

// ResetPassword handles password reset
func (h *AuthHandler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	var req domain.ResetPasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid_request", "Invalid request body")
		return
	}

	if err := h.authService.ResetPassword(r.Context(), &req); err != nil {
		switch err {
		case service.ErrInvalidToken:
			respondError(w, http.StatusBadRequest, "invalid_token", "Invalid or expired reset token")
		case service.ErrPasswordTooWeak:
			respondError(w, http.StatusBadRequest, "weak_password", err.Error())
		default:
			respondError(w, http.StatusInternalServerError, "internal_error", "Failed to reset password")
		}
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{
		"message": "Password reset successfully",
	})
}