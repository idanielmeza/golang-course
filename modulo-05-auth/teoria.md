# Módulo 5: Autenticación JWT y OAuth2

## Introducción

En este módulo aprenderemos a implementar sistemas de autenticación robustos en Go, incluyendo JWT (JSON Web Tokens), OAuth2, refresh tokens, y las mejores prácticas de seguridad para proteger aplicaciones web.

## 1. Fundamentos de Autenticación

### 1.1 Conceptos Clave

```go
// Autenticación vs Autorización

// Autenticación: ¿Quién eres?
// - Verifica la identidad del usuario
// - Login con credenciales
// - Tokens de sesión

// Autorización: ¿Qué puedes hacer?
// - Verifica permisos del usuario
// - Control de acceso basado en roles (RBAC)
// - Políticas de acceso

// Tipos de autenticación
type AuthType string

const (
    AuthTypeBasic   AuthType = "basic"    // Usuario y contraseña
    AuthTypeBearer  AuthType = "bearer"   // Token (JWT)
    AuthTypeOAuth2  AuthType = "oauth2"   // OAuth2
    AuthTypeAPIKey  AuthType = "api_key"  // API Key
)
```

### 1.2 Arquitectura de Autenticación

```go
// Domain models
type User struct {
    ID           string    `json:"id"`
    Email        string    `json:"email"`
    PasswordHash string    `json:"-"`
    Role         Role      `json:"role"`
    Permissions  []string  `json:"permissions"`
    MFA          *MFAInfo  `json:"mfa,omitempty"`
    CreatedAt    time.Time `json:"created_at"`
    UpdatedAt    time.Time `json:"updated_at"`
    LastLoginAt  *time.Time `json:"last_login_at,omitempty"`
}

type Session struct {
    ID           string    `json:"id"`
    UserID       string    `json:"user_id"`
    AccessToken  string    `json:"access_token"`
    RefreshToken string    `json:"refresh_token"`
    ExpiresAt    time.Time `json:"expires_at"`
    CreatedAt    time.Time `json:"created_at"`
    UserAgent    string    `json:"user_agent"`
    IP           string    `json:"ip"`
}

type MFAInfo struct {
    Enabled    bool      `json:"enabled"`
    Type       string    `json:"type"` // totp, sms, email
    Secret     string    `json:"-"`
    BackupCodes []string `json:"-"`
}
```

## 2. JWT (JSON Web Tokens)

### 2.1 Estructura y Funcionamiento

```go
import (
    "github.com/golang-jwt/jwt/v5"
)

// JWT Claims personalizados
type Claims struct {
    UserID      string   `json:"user_id"`
    Email       string   `json:"email"`
    Role        string   `json:"role"`
    Permissions []string `json:"permissions"`
    SessionID   string   `json:"session_id"`
    jwt.RegisteredClaims
}

// TokenManager gestiona tokens JWT
type TokenManager struct {
    secretKey       []byte
    issuer          string
    accessDuration  time.Duration
    refreshDuration time.Duration
}

func NewTokenManager(secretKey, issuer string) *TokenManager {
    return &TokenManager{
        secretKey:       []byte(secretKey),
        issuer:          issuer,
        accessDuration:  15 * time.Minute,
        refreshDuration: 7 * 24 * time.Hour,
    }
}

// GenerateTokenPair genera access y refresh tokens
func (tm *TokenManager) GenerateTokenPair(user *User) (*TokenPair, error) {
    now := time.Now()
    sessionID := uuid.New().String()
    
    // Access Token Claims
    accessClaims := Claims{
        UserID:      user.ID,
        Email:       user.Email,
        Role:        string(user.Role),
        Permissions: user.Permissions,
        SessionID:   sessionID,
        RegisteredClaims: jwt.RegisteredClaims{
            Issuer:    tm.issuer,
            Subject:   user.ID,
            IssuedAt:  jwt.NewNumericDate(now),
            ExpiresAt: jwt.NewNumericDate(now.Add(tm.accessDuration)),
            NotBefore: jwt.NewNumericDate(now),
            ID:        uuid.New().String(),
        },
    }
    
    // Crear access token
    accessToken := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
    accessTokenString, err := accessToken.SignedString(tm.secretKey)
    if err != nil {
        return nil, fmt.Errorf("generate access token: %w", err)
    }
    
    // Refresh Token Claims (minimal)
    refreshClaims := jwt.RegisteredClaims{
        Issuer:    tm.issuer,
        Subject:   user.ID,
        IssuedAt:  jwt.NewNumericDate(now),
        ExpiresAt: jwt.NewNumericDate(now.Add(tm.refreshDuration)),
        ID:        sessionID, // Link to session
    }
    
    // Crear refresh token
    refreshToken := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
    refreshTokenString, err := refreshToken.SignedString(tm.secretKey)
    if err != nil {
        return nil, fmt.Errorf("generate refresh token: %w", err)
    }
    
    return &TokenPair{
        AccessToken:  accessTokenString,
        RefreshToken: refreshTokenString,
        ExpiresIn:    int64(tm.accessDuration.Seconds()),
        TokenType:    "Bearer",
    }, nil
}

// ValidateToken valida y parsea un token
func (tm *TokenManager) ValidateToken(tokenString string) (*Claims, error) {
    token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
        // Verificar algoritmo
        if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
            return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
        }
        return tm.secretKey, nil
    })
    
    if err != nil {
        return nil, fmt.Errorf("parse token: %w", err)
    }
    
    claims, ok := token.Claims.(*Claims)
    if !ok || !token.Valid {
        return nil, fmt.Errorf("invalid token claims")
    }
    
    // Verificar issuer
    if claims.Issuer != tm.issuer {
        return nil, fmt.Errorf("invalid issuer")
    }
    
    return claims, nil
}
```

### 2.2 Manejo Seguro de Tokens

```go
// Token storage y blacklisting
type TokenStore interface {
    SaveSession(ctx context.Context, session *Session) error
    GetSession(ctx context.Context, sessionID string) (*Session, error)
    RevokeSession(ctx context.Context, sessionID string) error
    RevokeAllUserSessions(ctx context.Context, userID string) error
    IsTokenRevoked(ctx context.Context, tokenID string) (bool, error)
}

// Redis implementation
type RedisTokenStore struct {
    client *redis.Client
}

func (s *RedisTokenStore) SaveSession(ctx context.Context, session *Session) error {
    data, err := json.Marshal(session)
    if err != nil {
        return err
    }
    
    // Guardar sesión
    key := fmt.Sprintf("session:%s", session.ID)
    expiration := time.Until(session.ExpiresAt)
    
    if err := s.client.Set(ctx, key, data, expiration).Err(); err != nil {
        return err
    }
    
    // Agregar a índice de usuario
    userKey := fmt.Sprintf("user_sessions:%s", session.UserID)
    if err := s.client.SAdd(ctx, userKey, session.ID).Err(); err != nil {
        return err
    }
    
    return nil
}

func (s *RedisTokenStore) RevokeSession(ctx context.Context, sessionID string) error {
    session, err := s.GetSession(ctx, sessionID)
    if err != nil {
        return err
    }
    
    // Agregar a blacklist
    blacklistKey := fmt.Sprintf("blacklist:%s", sessionID)
    expiration := time.Until(session.ExpiresAt)
    
    if err := s.client.Set(ctx, blacklistKey, "1", expiration).Err(); err != nil {
        return err
    }
    
    // Eliminar sesión
    sessionKey := fmt.Sprintf("session:%s", sessionID)
    if err := s.client.Del(ctx, sessionKey).Err(); err != nil {
        return err
    }
    
    // Eliminar de índice de usuario
    userKey := fmt.Sprintf("user_sessions:%s", session.UserID)
    return s.client.SRem(ctx, userKey, sessionID).Err()
}

// Middleware para validar tokens
func JWTMiddleware(tm *TokenManager, store TokenStore) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            // Extraer token
            tokenString := extractBearerToken(r.Header.Get("Authorization"))
            if tokenString == "" {
                respondUnauthorized(w, "missing token")
                return
            }
            
            // Validar token
            claims, err := tm.ValidateToken(tokenString)
            if err != nil {
                respondUnauthorized(w, "invalid token")
                return
            }
            
            // Verificar si está en blacklist
            revoked, err := store.IsTokenRevoked(r.Context(), claims.SessionID)
            if err != nil || revoked {
                respondUnauthorized(w, "token revoked")
                return
            }
            
            // Agregar claims al contexto
            ctx := context.WithValue(r.Context(), "claims", claims)
            next.ServeHTTP(w, r.WithContext(ctx))
        })
    }
}
```

## 3. OAuth2

### 3.1 Implementación de OAuth2 Provider

```go
import (
    "golang.org/x/oauth2"
    "golang.org/x/oauth2/google"
    "golang.org/x/oauth2/github"
)

// OAuth2Manager gestiona proveedores OAuth2
type OAuth2Manager struct {
    providers map[string]*oauth2.Config
    store     StateStore
}

type StateStore interface {
    SaveState(ctx context.Context, state string, data *StateData) error
    GetState(ctx context.Context, state string) (*StateData, error)
    DeleteState(ctx context.Context, state string) error
}

type StateData struct {
    Provider    string    `json:"provider"`
    RedirectURL string    `json:"redirect_url"`
    CreatedAt   time.Time `json:"created_at"`
}

func NewOAuth2Manager(store StateStore) *OAuth2Manager {
    return &OAuth2Manager{
        providers: make(map[string]*oauth2.Config),
        store:     store,
    }
}

// RegisterProvider registra un proveedor OAuth2
func (m *OAuth2Manager) RegisterProvider(name string, config *oauth2.Config) {
    m.providers[name] = config
}

// Configuración de proveedores comunes
func setupOAuth2Providers(baseURL string) *OAuth2Manager {
    manager := NewOAuth2Manager(NewRedisStateStore())
    
    // Google
    manager.RegisterProvider("google", &oauth2.Config{
        ClientID:     os.Getenv("GOOGLE_CLIENT_ID"),
        ClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET"),
        RedirectURL:  baseURL + "/auth/google/callback",
        Scopes:       []string{"email", "profile"},
        Endpoint:     google.Endpoint,
    })
    
    // GitHub
    manager.RegisterProvider("github", &oauth2.Config{
        ClientID:     os.Getenv("GITHUB_CLIENT_ID"),
        ClientSecret: os.Getenv("GITHUB_CLIENT_SECRET"),
        RedirectURL:  baseURL + "/auth/github/callback",
        Scopes:       []string{"user:email"},
        Endpoint:     github.Endpoint,
    })
    
    return manager
}

// GetAuthURL genera URL de autorización
func (m *OAuth2Manager) GetAuthURL(provider, redirectURL string) (string, error) {
    config, ok := m.providers[provider]
    if !ok {
        return "", fmt.Errorf("provider not found: %s", provider)
    }
    
    // Generar state token
    state := generateSecureToken(32)
    
    // Guardar state
    stateData := &StateData{
        Provider:    provider,
        RedirectURL: redirectURL,
        CreatedAt:   time.Now(),
    }
    
    if err := m.store.SaveState(context.Background(), state, stateData); err != nil {
        return "", err
    }
    
    return config.AuthCodeURL(state, oauth2.AccessTypeOffline), nil
}

// HandleCallback maneja el callback de OAuth2
func (m *OAuth2Manager) HandleCallback(provider, code, state string) (*OAuth2User, error) {
    config, ok := m.providers[provider]
    if !ok {
        return nil, fmt.Errorf("provider not found: %s", provider)
    }
    
    // Validar state
    stateData, err := m.store.GetState(context.Background(), state)
    if err != nil {
        return nil, fmt.Errorf("invalid state")
    }
    
    if stateData.Provider != provider {
        return nil, fmt.Errorf("state provider mismatch")
    }
    
    // Eliminar state usado
    defer m.store.DeleteState(context.Background(), state)
    
    // Intercambiar código por token
    token, err := config.Exchange(context.Background(), code)
    if err != nil {
        return nil, fmt.Errorf("exchange token: %w", err)
    }
    
    // Obtener información del usuario
    return m.getUserInfo(provider, token)
}

// getUserInfo obtiene información del usuario desde el proveedor
func (m *OAuth2Manager) getUserInfo(provider string, token *oauth2.Token) (*OAuth2User, error) {
    switch provider {
    case "google":
        return m.getGoogleUserInfo(token)
    case "github":
        return m.getGitHubUserInfo(token)
    default:
        return nil, fmt.Errorf("unsupported provider: %s", provider)
    }
}

type OAuth2User struct {
    ID       string `json:"id"`
    Email    string `json:"email"`
    Name     string `json:"name"`
    Picture  string `json:"picture"`
    Provider string `json:"provider"`
}

// Ejemplo: obtener info de Google
func (m *OAuth2Manager) getGoogleUserInfo(token *oauth2.Token) (*OAuth2User, error) {
    client := m.providers["google"].Client(context.Background(), token)
    
    resp, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()
    
    var googleUser struct {
        ID      string `json:"id"`
        Email   string `json:"email"`
        Name    string `json:"name"`
        Picture string `json:"picture"`
    }
    
    if err := json.NewDecoder(resp.Body).Decode(&googleUser); err != nil {
        return nil, err
    }
    
    return &OAuth2User{
        ID:       googleUser.ID,
        Email:    googleUser.Email,
        Name:     googleUser.Name,
        Picture:  googleUser.Picture,
        Provider: "google",
    }, nil
}
```

### 3.2 Handlers OAuth2

```go
// OAuth2Handler maneja endpoints OAuth2
type OAuth2Handler struct {
    oauth2Manager *OAuth2Manager
    userService   *UserService
    tokenManager  *TokenManager
}

// InitiateOAuth2 inicia el flujo OAuth2
func (h *OAuth2Handler) InitiateOAuth2(w http.ResponseWriter, r *http.Request) {
    provider := chi.URLParam(r, "provider")
    redirectURL := r.URL.Query().Get("redirect_url")
    
    if redirectURL == "" {
        redirectURL = "/"
    }
    
    authURL, err := h.oauth2Manager.GetAuthURL(provider, redirectURL)
    if err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    
    http.Redirect(w, r, authURL, http.StatusTemporaryRedirect)
}

// HandleOAuth2Callback maneja el callback
func (h *OAuth2Handler) HandleOAuth2Callback(w http.ResponseWriter, r *http.Request) {
    provider := chi.URLParam(r, "provider")
    code := r.URL.Query().Get("code")
    state := r.URL.Query().Get("state")
    
    if code == "" || state == "" {
        http.Error(w, "missing code or state", http.StatusBadRequest)
        return
    }
    
    // Obtener usuario OAuth2
    oauth2User, err := h.oauth2Manager.HandleCallback(provider, code, state)
    if err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    
    // Buscar o crear usuario local
    user, err := h.userService.FindOrCreateFromOAuth2(oauth2User)
    if err != nil {
        http.Error(w, "failed to create user", http.StatusInternalServerError)
        return
    }
    
    // Generar tokens
    tokenPair, err := h.tokenManager.GenerateTokenPair(user)
    if err != nil {
        http.Error(w, "failed to generate tokens", http.StatusInternalServerError)
        return
    }
    
    // Responder con tokens o redirigir
    respondJSON(w, http.StatusOK, tokenPair)
}

// LinkOAuth2Account vincula una cuenta OAuth2 existente
func (h *OAuth2Handler) LinkOAuth2Account(w http.ResponseWriter, r *http.Request) {
    claims := getClaimsFromContext(r.Context())
    provider := chi.URLParam(r, "provider")
    
    var req struct {
        Code string `json:"code"`
    }
    
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "invalid request", http.StatusBadRequest)
        return
    }
    
    // Verificar que el usuario no tenga ya este proveedor vinculado
    hasProvider, err := h.userService.HasOAuth2Provider(claims.UserID, provider)
    if err != nil {
        http.Error(w, "internal error", http.StatusInternalServerError)
        return
    }
    
    if hasProvider {
        http.Error(w, "provider already linked", http.StatusConflict)
        return
    }
    
    // Procesar código OAuth2
    // ... similar al callback pero vinculando a usuario existente
}
```

## 4. Refresh Tokens y Gestión de Sesiones

### 4.1 Implementación de Refresh Tokens

```go
// RefreshTokenService gestiona refresh tokens
type RefreshTokenService struct {
    tokenManager *TokenManager
    sessionStore SessionStore
    userService  *UserService
}

// RefreshToken renueva un access token usando refresh token
func (s *RefreshTokenService) RefreshToken(ctx context.Context, refreshToken string) (*TokenPair, error) {
    // Validar refresh token
    claims, err := s.tokenManager.ValidateRefreshToken(refreshToken)
    if err != nil {
        return nil, fmt.Errorf("invalid refresh token: %w", err)
    }
    
    // Verificar sesión
    session, err := s.sessionStore.GetSession(ctx, claims.ID)
    if err != nil {
        return nil, fmt.Errorf("session not found")
    }
    
    if session.RefreshToken != refreshToken {
        // Posible ataque - revocar todas las sesiones del usuario
        s.sessionStore.RevokeAllUserSessions(ctx, session.UserID)
        return nil, fmt.Errorf("refresh token mismatch - sessions revoked")
    }
    
    // Obtener usuario actualizado
    user, err := s.userService.GetByID(ctx, session.UserID)
    if err != nil {
        return nil, fmt.Errorf("user not found")
    }
    
    if !user.Active {
        return nil, fmt.Errorf("user inactive")
    }
    
    // Generar nuevos tokens
    newTokenPair, err := s.tokenManager.GenerateTokenPair(user)
    if err != nil {
        return nil, err
    }
    
    // Actualizar sesión
    session.AccessToken = newTokenPair.AccessToken
    session.RefreshToken = newTokenPair.RefreshToken
    session.ExpiresAt = time.Now().Add(time.Duration(newTokenPair.ExpiresIn) * time.Second)
    
    if err := s.sessionStore.UpdateSession(ctx, session); err != nil {
        return nil, err
    }
    
    return newTokenPair, nil
}

// RotateRefreshToken implementa rotación de refresh tokens
func (s *RefreshTokenService) RotateRefreshToken(ctx context.Context, oldRefreshToken string) (*TokenPair, error) {
    // Similar a RefreshToken pero invalida el token anterior
    tokenPair, err := s.RefreshToken(ctx, oldRefreshToken)
    if err != nil {
        return nil, err
    }
    
    // Invalidar token anterior
    if err := s.sessionStore.InvalidateRefreshToken(ctx, oldRefreshToken); err != nil {
        // Log pero no fallar
        log.Printf("Failed to invalidate old refresh token: %v", err)
    }
    
    return tokenPair, nil
}
```

### 4.2 Gestión de Sesiones Concurrentes

```go
// SessionManager gestiona sesiones de usuario
type SessionManager struct {
    store          SessionStore
    maxConcurrent  int
    sessionTimeout time.Duration
}

func NewSessionManager(store SessionStore) *SessionManager {
    return &SessionManager{
        store:          store,
        maxConcurrent:  5, // Máximo 5 sesiones concurrentes
        sessionTimeout: 30 * 24 * time.Hour,
    }
}

// CreateSession crea una nueva sesión
func (m *SessionManager) CreateSession(ctx context.Context, user *User, deviceInfo *DeviceInfo) (*Session, error) {
    // Verificar límite de sesiones concurrentes
    sessions, err := m.store.GetUserSessions(ctx, user.ID)
    if err != nil {
        return nil, err
    }
    
    if len(sessions) >= m.maxConcurrent {
        // Eliminar la sesión más antigua
        oldestSession := m.findOldestSession(sessions)
        if err := m.store.RevokeSession(ctx, oldestSession.ID); err != nil {
            return nil, err
        }
    }
    
    // Crear nueva sesión
    session := &Session{
        ID:        uuid.New().String(),
        UserID:    user.ID,
        Device:    deviceInfo.Device,
        OS:        deviceInfo.OS,
        Browser:   deviceInfo.Browser,
        IP:        deviceInfo.IP,
        Location:  deviceInfo.Location,
        CreatedAt: time.Now(),
        ExpiresAt: time.Now().Add(m.sessionTimeout),
    }
    
    if err := m.store.SaveSession(ctx, session); err != nil {
        return nil, err
    }
    
    // Notificar nuevo login si es desde ubicación desconocida
    go m.checkAndNotifyNewLocation(user, deviceInfo)
    
    return session, nil
}

// GetActiveSessions obtiene sesiones activas del usuario
func (m *SessionManager) GetActiveSessions(ctx context.Context, userID string) ([]*SessionInfo, error) {
    sessions, err := m.store.GetUserSessions(ctx, userID)
    if err != nil {
        return nil, err
    }
    
    var activeSessions []*SessionInfo
    for _, session := range sessions {
        if session.ExpiresAt.After(time.Now()) {
            activeSessions = append(activeSessions, &SessionInfo{
                ID:        session.ID,
                Device:    session.Device,
                Location:  session.Location,
                IP:        session.IP,
                LastUsed:  session.LastUsed,
                CreatedAt: session.CreatedAt,
                Current:   session.ID == getCurrentSessionID(ctx),
            })
        }
    }
    
    return activeSessions, nil
}

// RevokeSession revoca una sesión específica
func (m *SessionManager) RevokeSession(ctx context.Context, userID, sessionID string) error {
    session, err := m.store.GetSession(ctx, sessionID)
    if err != nil {
        return err
    }
    
    // Verificar que la sesión pertenece al usuario
    if session.UserID != userID {
        return fmt.Errorf("session does not belong to user")
    }
    
    return m.store.RevokeSession(ctx, sessionID)
}
```

## 5. Seguridad Avanzada

### 5.1 Multi-Factor Authentication (MFA)

```go
// MFAService gestiona autenticación multifactor
type MFAService struct {
    userStore UserStore
    totpIssuer string
}

// SetupTOTP configura TOTP para un usuario
func (s *MFAService) SetupTOTP(ctx context.Context, userID string) (*TOTPSetup, error) {
    user, err := s.userStore.GetByID(ctx, userID)
    if err != nil {
        return nil, err
    }
    
    // Generar secret
    key, err := totp.Generate(totp.GenerateOpts{
        Issuer:      s.totpIssuer,
        AccountName: user.Email,
    })
    
    if err != nil {
        return nil, err
    }
    
    // Generar backup codes
    backupCodes := generateBackupCodes(8)
    
    // Guardar temporalmente (pendiente de confirmación)
    if err := s.userStore.SavePendingMFA(ctx, userID, &PendingMFA{
        Secret:      key.Secret(),
        BackupCodes: backupCodes,
        ExpiresAt:   time.Now().Add(10 * time.Minute),
    }); err != nil {
        return nil, err
    }
    
    return &TOTPSetup{
        Secret:      key.Secret(),
        QRCode:      key.Image(200, 200),
        BackupCodes: backupCodes,
    }, nil
}

// VerifyAndEnableTOTP verifica y habilita TOTP
func (s *MFAService) VerifyAndEnableTOTP(ctx context.Context, userID, code string) error {
    pendingMFA, err := s.userStore.GetPendingMFA(ctx, userID)
    if err != nil {
        return fmt.Errorf("no pending MFA setup")
    }
    
    // Verificar código
    if !totp.Validate(code, pendingMFA.Secret) {
        return fmt.Errorf("invalid code")
    }
    
    // Habilitar MFA
    return s.userStore.EnableMFA(ctx, userID, &MFAInfo{
        Enabled:     true,
        Type:        "totp",
        Secret:      pendingMFA.Secret,
        BackupCodes: hashBackupCodes(pendingMFA.BackupCodes),
        EnabledAt:   time.Now(),
    })
}

// VerifyMFA verifica código MFA
func (s *MFAService) VerifyMFA(ctx context.Context, userID, code string) error {
    user, err := s.userStore.GetByID(ctx, userID)
    if err != nil {
        return err
    }
    
    if user.MFA == nil || !user.MFA.Enabled {
        return fmt.Errorf("MFA not enabled")
    }
    
    // Intentar verificar como TOTP
    if totp.Validate(code, user.MFA.Secret) {
        return nil
    }
    
    // Intentar como backup code
    return s.verifyBackupCode(ctx, user, code)
}

func (s *MFAService) verifyBackupCode(ctx context.Context, user *User, code string) error {
    for i, hashedCode := range user.MFA.BackupCodes {
        if bcrypt.CompareHashAndPassword([]byte(hashedCode), []byte(code)) == nil {
            // Código válido - eliminarlo
            user.MFA.BackupCodes = append(
                user.MFA.BackupCodes[:i],
                user.MFA.BackupCodes[i+1:]...,
            )
            
            // Actualizar usuario
            if err := s.userStore.Update(ctx, user); err != nil {
                return err
            }
            
            return nil
        }
    }
    
    return fmt.Errorf("invalid backup code")
}
```

### 5.2 Protección contra Ataques

```go
// SecurityService implementa medidas de seguridad
type SecurityService struct {
    store        SecurityStore
    emailService EmailService
}

// LoginAttemptLimiter limita intentos de login
type LoginAttemptLimiter struct {
    maxAttempts  int
    lockDuration time.Duration
    store        AttemptStore
}

func (l *LoginAttemptLimiter) CheckAndRecordAttempt(ctx context.Context, identifier string, success bool) error {
    key := fmt.Sprintf("login_attempts:%s", identifier)
    
    if success {
        // Resetear contador en login exitoso
        return l.store.Delete(ctx, key)
    }
    
    // Incrementar intentos fallidos
    attempts, err := l.store.Increment(ctx, key, l.lockDuration)
    if err != nil {
        return err
    }
    
    if attempts >= l.maxAttempts {
        return &TooManyAttemptsError{
            Attempts:     attempts,
            LockedUntil:  time.Now().Add(l.lockDuration),
            LockDuration: l.lockDuration,
        }
    }
    
    return nil
}

// CSRF Protection
type CSRFProtection struct {
    tokenLength int
    store       TokenStore
}

func (c *CSRFProtection) GenerateToken(ctx context.Context, sessionID string) (string, error) {
    token := generateSecureToken(c.tokenLength)
    
    key := fmt.Sprintf("csrf:%s", sessionID)
    if err := c.store.Set(ctx, key, token, 24*time.Hour); err != nil {
        return "", err
    }
    
    return token, nil
}

func (c *CSRFProtection) ValidateToken(ctx context.Context, sessionID, token string) error {
    key := fmt.Sprintf("csrf:%s", sessionID)
    
    storedToken, err := c.store.Get(ctx, key)
    if err != nil {
        return fmt.Errorf("csrf token not found")
    }
    
    if !secureCompare(storedToken, token) {
        return fmt.Errorf("invalid csrf token")
    }
    
    // Rotar token después de uso
    return c.GenerateToken(ctx, sessionID)
}

// Middleware de seguridad
func SecurityHeaders() func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            // Security headers
            w.Header().Set("X-Content-Type-Options", "nosniff")
            w.Header().Set("X-Frame-Options", "DENY")
            w.Header().Set("X-XSS-Protection", "1; mode=block")
            w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
            w.Header().Set("Content-Security-Policy", 
                "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'")
            
            // HSTS para HTTPS
            if r.TLS != nil {
                w.Header().Set("Strict-Transport-Security", 
                    "max-age=31536000; includeSubDomains; preload")
            }
            
            next.ServeHTTP(w, r)
        })
    }
}
```

### 5.3 Auditoría y Logging

```go
// AuditLogger registra eventos de seguridad
type AuditLogger struct {
    store  AuditStore
    logger *zap.Logger
}

type AuditEvent struct {
    ID        string                 `json:"id"`
    UserID    string                 `json:"user_id"`
    Action    string                 `json:"action"`
    Resource  string                 `json:"resource"`
    Result    string                 `json:"result"`
    IP        string                 `json:"ip"`
    UserAgent string                 `json:"user_agent"`
    Details   map[string]interface{} `json:"details"`
    Timestamp time.Time              `json:"timestamp"`
}

func (a *AuditLogger) LogSecurityEvent(ctx context.Context, event *SecurityEvent) {
    auditEvent := &AuditEvent{
        ID:        uuid.New().String(),
        UserID:    event.UserID,
        Action:    event.Action,
        Resource:  event.Resource,
        Result:    event.Result,
        IP:        event.IP,
        UserAgent: event.UserAgent,
        Details:   event.Details,
        Timestamp: time.Now(),
    }
    
    // Guardar en store
    if err := a.store.Save(ctx, auditEvent); err != nil {
        a.logger.Error("Failed to save audit event", 
            zap.Error(err),
            zap.Any("event", auditEvent))
    }
    
    // Log estructurado
    a.logger.Info("Security event",
        zap.String("user_id", event.UserID),
        zap.String("action", event.Action),
        zap.String("result", event.Result),
        zap.String("ip", event.IP))
    
    // Alertas para eventos críticos
    if event.IsCritical() {
        go a.sendSecurityAlert(event)
    }
}

// Middleware de auditoría
func AuditMiddleware(auditLogger *AuditLogger) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            start := time.Now()
            
            // Wrapped response writer para capturar status
            wrapped := &responseWriter{ResponseWriter: w}
            
            // Ejecutar handler
            next.ServeHTTP(wrapped, r)
            
            // Log audit event
            claims := getClaimsFromContext(r.Context())
            
            event := &SecurityEvent{
                UserID:    claims.UserID,
                Action:    fmt.Sprintf("%s %s", r.Method, r.URL.Path),
                Resource:  r.URL.String(),
                Result:    statusToResult(wrapped.status),
                IP:        getClientIP(r),
                UserAgent: r.UserAgent(),
                Details: map[string]interface{}{
                    "duration": time.Since(start).String(),
                    "status":   wrapped.status,
                },
            }
            
            go auditLogger.LogSecurityEvent(r.Context(), event)
        })
    }
}
```

## 6. Mejores Prácticas de Seguridad

### 6.1 Almacenamiento Seguro de Credenciales

```go
// PasswordService gestiona contraseñas de forma segura
type PasswordService struct {
    minLength      int
    requireSpecial bool
    bcryptCost     int
}

func NewPasswordService() *PasswordService {
    return &PasswordService{
        minLength:      12,
        requireSpecial: true,
        bcryptCost:     14,
    }
}

// HashPassword hashea una contraseña
func (s *PasswordService) HashPassword(password string) (string, error) {
    // Validar fortaleza
    if err := s.ValidatePasswordStrength(password); err != nil {
        return "", err
    }
    
    // Hash con bcrypt
    hash, err := bcrypt.GenerateFromPassword([]byte(password), s.bcryptCost)
    if err != nil {
        return "", err
    }
    
    return string(hash), nil
}

// ValidatePasswordStrength valida la fortaleza de una contraseña
func (s *PasswordService) ValidatePasswordStrength(password string) error {
    if len(password) < s.minLength {
        return fmt.Errorf("password must be at least %d characters", s.minLength)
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
    
    if !hasUpper || !hasLower || !hasDigit {
        return fmt.Errorf("password must contain uppercase, lowercase, and digits")
    }
    
    if s.requireSpecial && !hasSpecial {
        return fmt.Errorf("password must contain special characters")
    }
    
    // Verificar contra lista de contraseñas comunes
    if isCommonPassword(password) {
        return fmt.Errorf("password is too common")
    }
    
    return nil
}

// Secrets management
type SecretsManager struct {
    kms KMSClient
}

func (s *SecretsManager) EncryptSensitiveData(data []byte) ([]byte, error) {
    // Generar DEK (Data Encryption Key)
    dek := make([]byte, 32)
    if _, err := rand.Read(dek); err != nil {
        return nil, err
    }
    
    // Encriptar DEK con KMS
    encryptedDEK, err := s.kms.Encrypt(dek)
    if err != nil {
        return nil, err
    }
    
    // Encriptar datos con DEK
    block, err := aes.NewCipher(dek)
    if err != nil {
        return nil, err
    }
    
    gcm, err := cipher.NewGCM(block)
    if err != nil {
        return nil, err
    }
    
    nonce := make([]byte, gcm.NonceSize())
    if _, err := rand.Read(nonce); err != nil {
        return nil, err
    }
    
    ciphertext := gcm.Seal(nonce, nonce, data, nil)
    
    // Retornar DEK encriptada + ciphertext
    return append(encryptedDEK, ciphertext...), nil
}
```

### 6.2 Rate Limiting y Throttling

```go
// AdvancedRateLimiter implementa rate limiting avanzado
type AdvancedRateLimiter struct {
    store        RateLimitStore
    rules        []RateLimitRule
    whitelistIPs map[string]bool
}

type RateLimitRule struct {
    Name        string
    Path        string
    Method      string
    MaxRequests int
    Window      time.Duration
    KeyFunc     func(*http.Request) string
}

func NewAdvancedRateLimiter() *AdvancedRateLimiter {
    return &AdvancedRateLimiter{
        store:        NewRedisRateLimitStore(),
        rules:        defaultRateLimitRules(),
        whitelistIPs: make(map[string]bool),
    }
}

func defaultRateLimitRules() []RateLimitRule {
    return []RateLimitRule{
        {
            Name:        "login",
            Path:        "/auth/login",
            Method:      "POST",
            MaxRequests: 5,
            Window:      15 * time.Minute,
            KeyFunc:     rateLimitByIP,
        },
        {
            Name:        "register",
            Path:        "/auth/register",
            Method:      "POST",
            MaxRequests: 3,
            Window:      time.Hour,
            KeyFunc:     rateLimitByIP,
        },
        {
            Name:        "api_general",
            Path:        "/api/",
            Method:      "*",
            MaxRequests: 1000,
            Window:      time.Hour,
            KeyFunc:     rateLimitByUser,
        },
    }
}

func (r *AdvancedRateLimiter) Middleware() func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
            // Skip whitelisted IPs
            if r.whitelistIPs[getClientIP(req)] {
                next.ServeHTTP(w, req)
                return
            }
            
            // Find matching rule
            rule := r.findMatchingRule(req)
            if rule == nil {
                next.ServeHTTP(w, req)
                return
            }
            
            // Get rate limit key
            key := rule.KeyFunc(req)
            limitKey := fmt.Sprintf("ratelimit:%s:%s", rule.Name, key)
            
            // Check rate limit
            allowed, remaining, resetAt, err := r.store.CheckAndIncrement(
                req.Context(),
                limitKey,
                rule.MaxRequests,
                rule.Window,
            )
            
            if err != nil {
                http.Error(w, "Internal error", http.StatusInternalServerError)
                return
            }
            
            // Set rate limit headers
            w.Header().Set("X-RateLimit-Limit", fmt.Sprintf("%d", rule.MaxRequests))
            w.Header().Set("X-RateLimit-Remaining", fmt.Sprintf("%d", remaining))
            w.Header().Set("X-RateLimit-Reset", fmt.Sprintf("%d", resetAt.Unix()))
            
            if !allowed {
                w.Header().Set("Retry-After", fmt.Sprintf("%d", int(time.Until(resetAt).Seconds())))
                http.Error(w, "Rate limit exceeded", http.StatusTooManyRequests)
                return
            }
            
            next.ServeHTTP(w, req)
        })
    }
}
```

## 7. Testing de Seguridad

### 7.1 Tests de Autenticación

```go
func TestJWTAuthentication(t *testing.T) {
    tm := NewTokenManager("test-secret", "test-issuer")
    
    t.Run("generate and validate token", func(t *testing.T) {
        user := &User{
            ID:    "user-123",
            Email: "test@example.com",
            Role:  RoleUser,
        }
        
        tokenPair, err := tm.GenerateTokenPair(user)
        assert.NoError(t, err)
        assert.NotEmpty(t, tokenPair.AccessToken)
        assert.NotEmpty(t, tokenPair.RefreshToken)
        
        claims, err := tm.ValidateToken(tokenPair.AccessToken)
        assert.NoError(t, err)
        assert.Equal(t, user.ID, claims.UserID)
        assert.Equal(t, user.Email, claims.Email)
    })
    
    t.Run("expired token", func(t *testing.T) {
        // Crear token con expiración en el pasado
        claims := &Claims{
            UserID: "user-123",
            RegisteredClaims: jwt.RegisteredClaims{
                ExpiresAt: jwt.NewNumericDate(time.Now().Add(-time.Hour)),
                IssuedAt:  jwt.NewNumericDate(time.Now().Add(-2 * time.Hour)),
            },
        }
        
        token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
        tokenString, _ := token.SignedString([]byte("test-secret"))
        
        _, err := tm.ValidateToken(tokenString)
        assert.Error(t, err)
        assert.Contains(t, err.Error(), "token is expired")
    })
}

func TestOAuth2Flow(t *testing.T) {
    // Mock OAuth2 server
    mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        switch r.URL.Path {
        case "/token":
            json.NewEncoder(w).Encode(map[string]interface{}{
                "access_token":  "mock-access-token",
                "refresh_token": "mock-refresh-token",
                "expires_in":    3600,
                "token_type":    "Bearer",
            })
        case "/userinfo":
            json.NewEncoder(w).Encode(map[string]interface{}{
                "id":      "oauth-123",
                "email":   "oauth@example.com",
                "name":    "OAuth User",
                "picture": "https://example.com/picture.jpg",
            })
        }
    }))
    defer mockServer.Close()
    
    // Test OAuth2 callback
    manager := NewOAuth2Manager(NewInMemoryStateStore())
    
    // Configurar provider mock
    manager.RegisterProvider("mock", &oauth2.Config{
        ClientID:     "mock-client",
        ClientSecret: "mock-secret",
        Endpoint: oauth2.Endpoint{
            TokenURL: mockServer.URL + "/token",
        },
    })
    
    // ... más tests
}
```

### 7.2 Tests de Seguridad

```go
func TestSecurityMiddleware(t *testing.T) {
    t.Run("CSRF protection", func(t *testing.T) {
        csrf := NewCSRFProtection(NewInMemoryTokenStore())
        
        handler := csrf.Middleware()(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            w.WriteHeader(http.StatusOK)
        }))
        
        // Request sin token CSRF
        req := httptest.NewRequest("POST", "/api/test", nil)
        rec := httptest.NewRecorder()
        
        handler.ServeHTTP(rec, req)
        assert.Equal(t, http.StatusForbidden, rec.Code)
        
        // Request con token válido
        token, _ := csrf.GenerateToken(context.Background(), "session-123")
        req.Header.Set("X-CSRF-Token", token)
        
        rec = httptest.NewRecorder()
        handler.ServeHTTP(rec, req)
        assert.Equal(t, http.StatusOK, rec.Code)
    })
    
    t.Run("rate limiting", func(t *testing.T) {
        limiter := NewRateLimiter(2, time.Minute) // 2 requests per minute
        
        handler := limiter.Middleware()(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            w.WriteHeader(http.StatusOK)
        }))
        
        // Primeras 2 requests OK
        for i := 0; i < 2; i++ {
            req := httptest.NewRequest("GET", "/api/test", nil)
            req.RemoteAddr = "127.0.0.1:1234"
            rec := httptest.NewRecorder()
            
            handler.ServeHTTP(rec, req)
            assert.Equal(t, http.StatusOK, rec.Code)
        }
        
        // Tercera request bloqueada
        req := httptest.NewRequest("GET", "/api/test", nil)
        req.RemoteAddr = "127.0.0.1:1234"
        rec := httptest.NewRecorder()
        
        handler.ServeHTTP(rec, req)
        assert.Equal(t, http.StatusTooManyRequests, rec.Code)
    })
}

// Security compliance tests
func TestPasswordPolicy(t *testing.T) {
    ps := NewPasswordService()
    
    tests := []struct {
        name     string
        password string
        wantErr  bool
    }{
        {"too short", "Short1!", true},
        {"no uppercase", "verylongpassword123!", true},
        {"no lowercase", "VERYLONGPASSWORD123!", true},
        {"no digit", "VeryLongPassword!", true},
        {"no special", "VeryLongPassword123", true},
        {"common password", "Password123!", true},
        {"valid password", "MyV3ry$ecureP@ssw0rd!", false},
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            err := ps.ValidatePasswordStrength(tt.password)
            if tt.wantErr {
                assert.Error(t, err)
            } else {
                assert.NoError(t, err)
            }
        })
    }
}
```

## Conclusión

En este módulo hemos cubierto aspectos fundamentales de autenticación y seguridad:

1. **JWT**: Implementación completa con access y refresh tokens
2. **OAuth2**: Integración con proveedores externos
3. **Gestión de Sesiones**: Control de sesiones concurrentes y dispositivos
4. **MFA**: Autenticación multifactor con TOTP
5. **Seguridad**: Rate limiting, CSRF, auditoría
6. **Mejores Prácticas**: Almacenamiento seguro, headers de seguridad
7. **Testing**: Pruebas completas de seguridad

La seguridad es un aspecto crítico en cualquier aplicación. Los conceptos aprendidos proporcionan una base sólida para implementar autenticación robusta y segura.

## Recursos Adicionales

- [JWT.io](https://jwt.io/)
- [OAuth 2.0](https://oauth.net/2/)
- [OWASP Authentication Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Authentication_Cheat_Sheet.html)
- [Go Crypto](https://pkg.go.dev/crypto)
- [Security Headers](https://securityheaders.com/)