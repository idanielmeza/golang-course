package service

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	
	"auth-system/internal/auth"
	"auth-system/internal/domain"
	"auth-system/internal/repository"
	"auth-system/internal/security"
)

// AuthService handles authentication operations
type AuthService struct {
	userRepo     repository.UserRepository
	sessionRepo  repository.SessionRepository
	auditRepo    repository.AuditRepository
	jwtManager   *auth.JWTManager
	mfaManager   *auth.MFAManager
	oauth2Manager *auth.OAuth2Manager
	passwordSvc  *security.PasswordService
	emailSvc     EmailService
}

// NewAuthService creates a new auth service
func NewAuthService(
	userRepo repository.UserRepository,
	sessionRepo repository.SessionRepository,
	auditRepo repository.AuditRepository,
	jwtManager *auth.JWTManager,
	mfaManager *auth.MFAManager,
	oauth2Manager *auth.OAuth2Manager,
	passwordSvc *security.PasswordService,
	emailSvc EmailService,
) *AuthService {
	return &AuthService{
		userRepo:      userRepo,
		sessionRepo:   sessionRepo,
		auditRepo:     auditRepo,
		jwtManager:    jwtManager,
		mfaManager:    mfaManager,
		oauth2Manager: oauth2Manager,
		passwordSvc:   passwordSvc,
		emailSvc:      emailSvc,
	}
}

// Register registers a new user
func (s *AuthService) Register(ctx context.Context, req *domain.RegisterRequest, deviceInfo *domain.DeviceInfo) (*domain.User, error) {
	// Check if user already exists
	existingUser, _ := s.userRepo.GetByEmail(ctx, req.Email)
	if existingUser != nil {
		return nil, ErrEmailAlreadyExists
	}

	// Check username availability
	existingUser, _ = s.userRepo.GetByUsername(ctx, req.Username)
	if existingUser != nil {
		return nil, ErrUsernameAlreadyExists
	}

	// Hash password
	hashedPassword, err := s.passwordSvc.HashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	// Create user
	user := &domain.User{
		ID:            uuid.New().String(),
		Email:         req.Email,
		Username:      req.Username,
		PasswordHash:  hashedPassword,
		EmailVerified: false,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}

	// Send verification email
	go s.sendVerificationEmail(user)

	// Audit log
	s.auditLog(ctx, user.ID, domain.ActionRegister, "user", domain.ResultSuccess, deviceInfo, nil)

	return user, nil
}

// Login authenticates a user
func (s *AuthService) Login(ctx context.Context, req *domain.LoginRequest, deviceInfo *domain.DeviceInfo) (*domain.AuthResponse, error) {
	// Get user by email
	user, err := s.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		// Log failed attempt
		s.auditLog(ctx, "", domain.ActionFailedLogin, "login", domain.ResultFailure, deviceInfo, 
			map[string]interface{}{"email": req.Email, "reason": "user_not_found"})
		return nil, ErrInvalidCredentials
	}

	// Check if account is locked
	if user.LockedUntil != nil && user.LockedUntil.After(time.Now()) {
		s.auditLog(ctx, user.ID, domain.ActionFailedLogin, "login", domain.ResultBlocked, deviceInfo,
			map[string]interface{}{"reason": "account_locked"})
		return nil, ErrAccountLocked
	}

	// Verify password
	if err := s.passwordSvc.VerifyPassword(req.Password, user.PasswordHash); err != nil {
		// Increment failed attempts
		user.FailedAttempts++
		
		// Lock account if too many failed attempts
		if user.FailedAttempts >= 5 {
			lockUntil := time.Now().Add(30 * time.Minute)
			user.LockedUntil = &lockUntil
			
			s.auditLog(ctx, user.ID, domain.ActionAccountLocked, "account", domain.ResultSuccess, deviceInfo,
				map[string]interface{}{"failed_attempts": user.FailedAttempts})
			
			// Send security alert
			go s.sendSecurityAlert(user, "Account locked due to multiple failed login attempts")
		}
		
		s.userRepo.Update(ctx, user)
		
		s.auditLog(ctx, user.ID, domain.ActionFailedLogin, "login", domain.ResultFailure, deviceInfo,
			map[string]interface{}{"reason": "invalid_password", "attempts": user.FailedAttempts})
		
		return nil, ErrInvalidCredentials
	}

	// Reset failed attempts on successful login
	if user.FailedAttempts > 0 {
		user.FailedAttempts = 0
		user.LockedUntil = nil
		s.userRepo.Update(ctx, user)
	}

	// Check if email is verified
	if !user.EmailVerified {
		return nil, ErrEmailNotVerified
	}

	// Check MFA
	if user.MFAEnabled {
		if req.MFACode == "" {
			// Generate temporary MFA token
			mfaToken, err := s.jwtManager.GenerateMFAToken(user.ID, user.Email, user.Username)
			if err != nil {
				return nil, fmt.Errorf("generate MFA token: %w", err)
			}
			
			return &domain.AuthResponse{
				RequiresMFA:  true,
				AccessToken:  mfaToken,
				TokenType:    "Bearer",
			}, nil
		}
		
		// Validate MFA code
		if !s.mfaManager.ValidateTOTP(req.MFACode, *user.MFASecret) {
			// Check backup codes
			index, valid := s.mfaManager.ValidateBackupCode(req.MFACode, user.BackupCodes)
			if !valid {
				s.auditLog(ctx, user.ID, domain.ActionFailedLogin, "login", domain.ResultFailure, deviceInfo,
					map[string]interface{}{"reason": "invalid_mfa"})
				return nil, ErrInvalidMFACode
			}
			
			// Remove used backup code
			user.BackupCodes = append(user.BackupCodes[:index], user.BackupCodes[index+1:]...)
			s.userRepo.Update(ctx, user)
			
			// Notify user that backup code was used
			go s.sendSecurityAlert(user, "A backup code was used to access your account")
		}
	}

	// Create session
	session, err := s.createSession(ctx, user, deviceInfo)
	if err != nil {
		return nil, err
	}

	// Generate tokens
	accessToken, refreshToken, expiresIn, err := s.jwtManager.GenerateTokenPair(
		user.ID, user.Email, user.Username, session.ID, user.MFAEnabled, true)
	if err != nil {
		return nil, fmt.Errorf("generate tokens: %w", err)
	}

	// Update session with refresh token
	session.RefreshToken = refreshToken
	if err := s.sessionRepo.Update(ctx, session); err != nil {
		return nil, fmt.Errorf("update session: %w", err)
	}

	// Update last login
	now := time.Now()
	user.LastLoginAt = &now
	user.LastLoginIP = &deviceInfo.IP
	s.userRepo.Update(ctx, user)

	// Audit log
	s.auditLog(ctx, user.ID, domain.ActionLogin, "session", domain.ResultSuccess, deviceInfo,
		map[string]interface{}{"session_id": session.ID})

	// Check for new location/device
	go s.checkNewLocationOrDevice(ctx, user, deviceInfo)

	return &domain.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int(expiresIn),
		User:         user,
		SessionID:    session.ID,
	}, nil
}

// RefreshToken refreshes an access token
func (s *AuthService) RefreshToken(ctx context.Context, refreshToken string, deviceInfo *domain.DeviceInfo) (*domain.AuthResponse, error) {
	// Validate refresh token
	claims, err := s.jwtManager.ValidateToken(refreshToken, auth.TokenTypeRefresh)
	if err != nil {
		return nil, ErrInvalidToken
	}

	// Get session
	session, err := s.sessionRepo.GetByID(ctx, claims.SessionID)
	if err != nil {
		return nil, ErrSessionNotFound
	}

	// Verify refresh token matches
	if session.RefreshToken != refreshToken {
		// Possible token theft - revoke all sessions
		s.sessionRepo.RevokeAllUserSessions(ctx, session.UserID)
		
		user, _ := s.userRepo.GetByID(ctx, session.UserID)
		go s.sendSecurityAlert(user, "All sessions revoked due to suspicious activity")
		
		return nil, ErrInvalidToken
	}

	// Check if session is still valid
	if session.ExpiresAt.Before(time.Now()) {
		return nil, ErrSessionExpired
	}

	// Get user
	user, err := s.userRepo.GetByID(ctx, session.UserID)
	if err != nil {
		return nil, ErrUserNotFound
	}

	// Generate new tokens
	newAccessToken, newRefreshToken, expiresIn, err := s.jwtManager.GenerateTokenPair(
		user.ID, user.Email, user.Username, session.ID, user.MFAEnabled, true)
	if err != nil {
		return nil, fmt.Errorf("generate tokens: %w", err)
	}

	// Update session with new refresh token (rotation)
	session.RefreshToken = newRefreshToken
	session.LastActivity = time.Now()
	if err := s.sessionRepo.Update(ctx, session); err != nil {
		return nil, fmt.Errorf("update session: %w", err)
	}

	return &domain.AuthResponse{
		AccessToken:  newAccessToken,
		RefreshToken: newRefreshToken,
		TokenType:    "Bearer",
		ExpiresIn:    int(expiresIn),
		User:         user,
		SessionID:    session.ID,
	}, nil
}

// Logout logs out a user
func (s *AuthService) Logout(ctx context.Context, userID, sessionID string, deviceInfo *domain.DeviceInfo) error {
	// Revoke session
	if err := s.sessionRepo.Revoke(ctx, sessionID); err != nil {
		return err
	}

	// Audit log
	s.auditLog(ctx, userID, domain.ActionLogout, "session", domain.ResultSuccess, deviceInfo,
		map[string]interface{}{"session_id": sessionID})

	return nil
}

// Helper methods

func (s *AuthService) createSession(ctx context.Context, user *domain.User, deviceInfo *domain.DeviceInfo) (*domain.Session, error) {
	// Check concurrent sessions
	sessions, err := s.sessionRepo.GetUserSessions(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	// Limit concurrent sessions
	if len(sessions) >= 5 {
		// Revoke oldest session
		oldestSession := sessions[0]
		for _, session := range sessions {
			if session.CreatedAt.Before(oldestSession.CreatedAt) {
				oldestSession = session
			}
		}
		s.sessionRepo.Revoke(ctx, oldestSession.ID)
	}

	// Get location info
	locationInfo, _ := s.getLocationInfo(deviceInfo.IP)

	// Create new session
	session := &domain.Session{
		ID:           uuid.New().String(),
		UserID:       user.ID,
		Device:       deviceInfo.Device,
		OS:           deviceInfo.OS,
		Browser:      deviceInfo.Browser,
		IP:           deviceInfo.IP,
		Location:     locationInfo.City + ", " + locationInfo.Country,
		Country:      locationInfo.Country,
		City:         locationInfo.City,
		LastActivity: time.Now(),
		ExpiresAt:    time.Now().Add(7 * 24 * time.Hour), // 7 days
		CreatedAt:    time.Now(),
	}

	if err := s.sessionRepo.Create(ctx, session); err != nil {
		return nil, fmt.Errorf("create session: %w", err)
	}

	return session, nil
}

func (s *AuthService) auditLog(ctx context.Context, userID string, action domain.AuditAction, resource string, result domain.AuditResult, deviceInfo *domain.DeviceInfo, details map[string]interface{}) {
	audit := &domain.AuditLog{
		ID:        uuid.New().String(),
		UserID:    userID,
		Action:    action,
		Resource:  resource,
		Result:    result,
		IP:        deviceInfo.IP,
		UserAgent: deviceInfo.UserAgent,
		Details:   details,
		CreatedAt: time.Now(),
	}
	
	s.auditRepo.Create(ctx, audit)
}

func (s *AuthService) sendVerificationEmail(user *domain.User) {
	// Implementation would send actual email
	// For now, just log
	fmt.Printf("Sending verification email to %s\n", user.Email)
}

func (s *AuthService) sendSecurityAlert(user *domain.User, message string) {
	// Implementation would send actual email
	// For now, just log
	fmt.Printf("Security alert for %s: %s\n", user.Email, message)
}

func (s *AuthService) checkNewLocationOrDevice(ctx context.Context, user *domain.User, deviceInfo *domain.DeviceInfo) {
	// Check if this is a new device or location
	// Implementation would check session history
}

func (s *AuthService) getLocationInfo(ip string) (*domain.LocationInfo, error) {
	// Implementation would use IP geolocation service
	// For now, return mock data
	return &domain.LocationInfo{
		IP:      ip,
		Country: "United States",
		City:    "New York",
	}, nil
}