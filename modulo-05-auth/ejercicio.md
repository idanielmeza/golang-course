# Ejercicio: Sistema de Autenticación Completo

## Objetivo

Implementar un sistema de autenticación robusto que incluya JWT, OAuth2, MFA (autenticación multifactor), gestión de sesiones, y todas las mejores prácticas de seguridad aprendidas en el módulo.

## Requisitos del Proyecto

### 1. Funcionalidades Principales

El sistema debe incluir:

1. **Autenticación Local**
   - Registro con validación de email
   - Login con email/contraseña
   - Recuperación de contraseña
   - Cambio de contraseña

2. **OAuth2**
   - Login con Google
   - Login con GitHub
   - Vinculación de cuentas OAuth2

3. **JWT y Sesiones**
   - Access tokens con corta duración
   - Refresh tokens con rotación
   - Gestión de sesiones múltiples
   - Revocación de tokens

4. **MFA (Multi-Factor Authentication)**
   - TOTP (Google Authenticator)
   - Códigos de respaldo
   - SMS (opcional)

5. **Seguridad**
   - Rate limiting por endpoint
   - Protección CSRF
   - Detección de ubicaciones sospechosas
   - Auditoría de eventos

### 2. Estructura del Proyecto

```
auth-system/
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── auth/
│   │   ├── jwt.go
│   │   ├── oauth2.go
│   │   └── mfa.go
│   ├── config/
│   │   └── config.go
│   ├── domain/
│   │   ├── user.go
│   │   ├── session.go
│   │   └── audit.go
│   ├── handler/
│   │   ├── auth.go
│   │   ├── oauth2.go
│   │   ├── mfa.go
│   │   └── account.go
│   ├── middleware/
│   │   ├── auth.go
│   │   ├── security.go
│   │   └── ratelimit.go
│   ├── repository/
│   │   ├── user.go
│   │   ├── session.go
│   │   └── audit.go
│   ├── service/
│   │   ├── auth.go
│   │   ├── email.go
│   │   └── security.go
│   └── security/
│       ├── password.go
│       ├── csrf.go
│       └── encryption.go
├── pkg/
│   ├── validator/
│   ├── mailer/
│   └── sms/
├── web/
│   ├── templates/
│   └── static/
├── migrations/
├── docker-compose.yml
├── Makefile
└── .env.example
```

### 3. Modelos de Datos

```go
// User model
type User struct {
    ID              string    `json:"id"`
    Email           string    `json:"email"`
    Username        string    `json:"username"`
    PasswordHash    string    `json:"-"`
    EmailVerified   bool      `json:"email_verified"`
    PhoneNumber     *string   `json:"phone_number,omitempty"`
    PhoneVerified   bool      `json:"phone_verified"`
    MFAEnabled      bool      `json:"mfa_enabled"`
    MFASecret       *string   `json:"-"`
    BackupCodes     []string  `json:"-"`
    ProfilePicture  *string   `json:"profile_picture,omitempty"`
    LastLoginAt     *time.Time `json:"last_login_at,omitempty"`
    LastLoginIP     *string   `json:"-"`
    FailedAttempts  int       `json:"-"`
    LockedUntil     *time.Time `json:"-"`
    CreatedAt       time.Time `json:"created_at"`
    UpdatedAt       time.Time `json:"updated_at"`
}

// OAuth2Account model
type OAuth2Account struct {
    ID          string    `json:"id"`
    UserID      string    `json:"user_id"`
    Provider    string    `json:"provider"`
    ProviderID  string    `json:"provider_id"`
    Email       string    `json:"email"`
    AccessToken string    `json:"-"`
    CreatedAt   time.Time `json:"created_at"`
}

// Session model
type Session struct {
    ID            string    `json:"id"`
    UserID        string    `json:"user_id"`
    RefreshToken  string    `json:"-"`
    Device        string    `json:"device"`
    OS            string    `json:"os"`
    Browser       string    `json:"browser"`
    IP            string    `json:"ip"`
    Location      string    `json:"location"`
    LastActivity  time.Time `json:"last_activity"`
    ExpiresAt     time.Time `json:"expires_at"`
    CreatedAt     time.Time `json:"created_at"`
}

// AuditLog model
type AuditLog struct {
    ID         string                 `json:"id"`
    UserID     string                 `json:"user_id"`
    Action     string                 `json:"action"`
    Resource   string                 `json:"resource"`
    Result     string                 `json:"result"`
    IP         string                 `json:"ip"`
    UserAgent  string                 `json:"user_agent"`
    Details    map[string]interface{} `json:"details"`
    CreatedAt  time.Time              `json:"created_at"`
}
```

### 4. Endpoints Requeridos

#### Autenticación Local
- `POST /auth/register` - Registro de usuario
- `POST /auth/login` - Login
- `POST /auth/logout` - Logout
- `POST /auth/refresh` - Refresh token
- `POST /auth/verify-email` - Verificar email
- `POST /auth/forgot-password` - Solicitar reset de contraseña
- `POST /auth/reset-password` - Resetear contraseña
- `POST /auth/resend-verification` - Reenviar email de verificación

#### OAuth2
- `GET /auth/oauth/{provider}` - Iniciar flujo OAuth2
- `GET /auth/oauth/{provider}/callback` - Callback OAuth2
- `POST /auth/oauth/link` - Vincular cuenta OAuth2
- `DELETE /auth/oauth/{provider}` - Desvincular cuenta OAuth2

#### MFA
- `POST /mfa/setup` - Configurar MFA
- `POST /mfa/verify-setup` - Verificar y activar MFA
- `POST /mfa/verify` - Verificar código MFA
- `POST /mfa/disable` - Desactivar MFA
- `GET /mfa/backup-codes` - Obtener códigos de respaldo
- `POST /mfa/regenerate-backup-codes` - Regenerar códigos

#### Gestión de Cuenta
- `GET /account/profile` - Obtener perfil
- `PUT /account/profile` - Actualizar perfil
- `POST /account/change-password` - Cambiar contraseña
- `GET /account/sessions` - Listar sesiones activas
- `DELETE /account/sessions/{id}` - Cerrar sesión específica
- `DELETE /account/sessions` - Cerrar todas las sesiones
- `GET /account/security-logs` - Ver logs de seguridad
- `DELETE /account` - Eliminar cuenta

### 5. Implementación de Características

#### 5.1 Rate Limiting Avanzado

Implementar diferentes límites según el endpoint:
- Login: 5 intentos por 15 minutos
- Register: 3 por hora
- Password reset: 3 por hora
- API general: 1000 por hora para usuarios autenticados
- MFA verify: 10 por 5 minutos

#### 5.2 Detección de Anomalías

- Detectar login desde nueva ubicación
- Detectar cambios de dispositivo
- Alertar actividad sospechosa
- Bloqueo automático ante comportamiento anómalo

#### 5.3 Notificaciones

Enviar notificaciones para:
- Nuevo dispositivo detectado
- Login desde ubicación desconocida
- Cambio de contraseña
- MFA activado/desactivado
- Intento de login fallido (después de 3 intentos)

#### 5.4 Seguridad de Contraseñas

- Mínimo 12 caracteres
- Debe incluir mayúsculas, minúsculas, números y símbolos
- Verificación contra lista de contraseñas comunes
- Historial de contraseñas (no repetir últimas 5)
- Expiración opcional de contraseñas

### 6. Configuración y Variables de Entorno

```env
# Server
PORT=8080
ENV=development

# Database
DATABASE_URL=postgres://user:pass@localhost/authdb

# Redis
REDIS_URL=redis://localhost:6379

# JWT
JWT_SECRET=your-super-secret-key
JWT_ISSUER=auth-system
ACCESS_TOKEN_DURATION=15m
REFRESH_TOKEN_DURATION=7d

# OAuth2 - Google
GOOGLE_CLIENT_ID=
GOOGLE_CLIENT_SECRET=

# OAuth2 - GitHub
GITHUB_CLIENT_ID=
GITHUB_CLIENT_SECRET=

# Email
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USER=
SMTP_PASS=
EMAIL_FROM=noreply@example.com

# SMS (Twilio)
TWILIO_ACCOUNT_SID=
TWILIO_AUTH_TOKEN=
TWILIO_FROM_NUMBER=

# Security
BCRYPT_COST=14
MFA_ISSUER=AuthSystem
SESSION_MAX_CONCURRENT=5

# External Services
IPINFO_TOKEN= # For location detection
HIBP_API_KEY= # For password breach check
```

### 7. Criterios de Evaluación

1. **Funcionalidad Completa** (25%)
   - Todos los endpoints funcionando
   - Flujos completos de autenticación
   - MFA funcionando correctamente

2. **Seguridad** (30%)
   - Implementación correcta de JWT
   - Rate limiting efectivo
   - Protección contra ataques comunes
   - Auditoría completa

3. **Código y Arquitectura** (20%)
   - Separación de responsabilidades
   - Código limpio y mantenible
   - Manejo de errores apropiado

4. **Testing** (15%)
   - Tests unitarios para servicios críticos
   - Tests de integración para flujos completos
   - Tests de seguridad

5. **Documentación** (10%)
   - API bien documentada
   - Instrucciones de instalación
   - Guía de seguridad

### 8. Extras Opcionales

1. **WebAuthn/FIDO2**: Soporte para llaves de seguridad
2. **Biometría**: Soporte para Face ID/Touch ID (mobile)
3. **Magic Links**: Login sin contraseña
4. **Social Login adicional**: Facebook, Twitter, etc.
5. **Dashboard de administración**: Panel para gestionar usuarios
6. **Webhook Events**: Notificar eventos a sistemas externos
7. **API Keys**: Sistema de API keys para acceso programático

### 9. Testing Requerido

```go
// Ejemplo de test para flujo completo
func TestCompleteAuthFlow(t *testing.T) {
    // 1. Register
    // 2. Verify email
    // 3. Login
    // 4. Setup MFA
    // 5. Login with MFA
    // 6. Refresh token
    // 7. Logout
}

// Test de seguridad
func TestSecurityMeasures(t *testing.T) {
    // Test rate limiting
    // Test CSRF protection
    // Test session hijacking prevention
    // Test password policies
}
```

### 10. Entregables

1. **Código fuente** completo con estructura definida
2. **Docker Compose** para levantar todos los servicios
3. **Makefile** con comandos útiles
4. **Documentación API** (OpenAPI/Swagger)
5. **Guía de seguridad** explicando las medidas implementadas
6. **Tests** con al menos 70% de cobertura en partes críticas
7. **Demo** funcional con UI básica o Postman collection

### 11. UI Mínima Requerida

Crear páginas HTML básicas para:
- Login
- Registro
- Setup MFA (con QR code)
- Dashboard con sesiones activas
- Recuperación de contraseña

## Recursos Recomendados

- [OWASP Authentication Guide](https://cheatsheetseries.owasp.org/cheatsheets/Authentication_Cheat_Sheet.html)
- [JWT Best Practices](https://datatracker.ietf.org/doc/html/rfc8725)
- [OAuth 2.0 Security Best Practices](https://datatracker.ietf.org/doc/html/draft-ietf-oauth-security-topics)
- [Go-Guardian](https://github.com/shaj13/go-guardian)
- [Authboss](https://github.com/volatiletech/authboss)

## Tiempo Estimado

- **Implementación básica**: 15-20 horas
- **Funcionalidades completas**: 25-30 horas
- **Con extras**: 35-40 horas

¡Buena suerte con la implementación!