# Sistema de Autenticación Completo

Sistema de autenticación robusto implementado en Go que incluye JWT, OAuth2, MFA, gestión de sesiones y mejores prácticas de seguridad.

## Características

- 🔐 **Autenticación Local**: Registro, login, recuperación de contraseña
- 🌐 **OAuth2**: Integración con Google y GitHub
- 📱 **MFA/2FA**: Soporte para TOTP (Google Authenticator)
- 🔑 **JWT**: Access y refresh tokens con rotación
- 🛡️ **Seguridad**: Rate limiting, CSRF, auditoría, detección de anomalías
- 📧 **Notificaciones**: Email y SMS para alertas de seguridad
- 🔄 **Gestión de Sesiones**: Control de sesiones múltiples y dispositivos

## Requisitos

- Go 1.21+
- PostgreSQL 15+
- Redis 7+
- Docker y Docker Compose (opcional)

## Instalación

1. **Clonar el repositorio**
```bash
git clone <repository-url>
cd auth-system
```

2. **Configurar variables de entorno**
```bash
cp .env.example .env
# Editar .env con tu configuración
```

3. **Levantar servicios con Docker**
```bash
make docker-up
```

4. **Ejecutar migraciones**
```bash
make migrate-up
```

5. **Ejecutar la aplicación**
```bash
make run
```

## Configuración

### Variables de Entorno Principales

```env
# JWT
JWT_SECRET=tu-clave-secreta-super-segura
JWT_ISSUER=auth-system

# OAuth2
GOOGLE_CLIENT_ID=tu-client-id
GOOGLE_CLIENT_SECRET=tu-client-secret

# Email (usando MailHog en desarrollo)
SMTP_HOST=localhost
SMTP_PORT=1025

# Seguridad
BCRYPT_COST=14
MFA_ISSUER=AuthSystem
```

## Uso de la API

### Autenticación Local

#### Registro
```bash
POST /auth/register
{
    "email": "user@example.com",
    "username": "johndoe",
    "password": "SecureP@ssw0rd123"
}
```

#### Login
```bash
POST /auth/login
{
    "email": "user@example.com",
    "password": "SecureP@ssw0rd123"
}
```

#### Login con MFA
```bash
# Paso 1: Login inicial
POST /auth/login
{
    "email": "user@example.com",
    "password": "SecureP@ssw0rd123"
}

# Respuesta con requires_mfa: true

# Paso 2: Verificar MFA
POST /auth/mfa/verify
Authorization: Bearer <mfa-token>
{
    "code": "123456"
}
```

### OAuth2

#### Iniciar flujo OAuth2
```bash
GET /auth/oauth/google
GET /auth/oauth/github
```

### MFA

#### Configurar MFA
```bash
POST /mfa/setup
Authorization: Bearer <token>

# Respuesta incluye QR code y códigos de respaldo
```

#### Verificar configuración MFA
```bash
POST /mfa/verify-setup
Authorization: Bearer <token>
{
    "code": "123456"
}
```

### Gestión de Cuenta

#### Ver sesiones activas
```bash
GET /account/sessions
Authorization: Bearer <token>
```

#### Cerrar sesión específica
```bash
DELETE /account/sessions/:id
Authorization: Bearer <token>
```

#### Ver logs de seguridad
```bash
GET /account/security-logs
Authorization: Bearer <token>
```

## Arquitectura

```
auth-system/
├── cmd/server/          # Punto de entrada
├── internal/
│   ├── auth/           # JWT, OAuth2, MFA
│   ├── config/         # Configuración
│   ├── domain/         # Modelos de dominio
│   ├── handler/        # HTTP handlers
│   ├── middleware/     # Middleware HTTP
│   ├── repository/     # Capa de datos
│   ├── service/        # Lógica de negocio
│   └── security/       # Utilidades de seguridad
├── migrations/         # Migraciones SQL
├── web/               # Frontend básico
└── pkg/               # Paquetes reutilizables
```

## Seguridad

### Medidas Implementadas

1. **Contraseñas**
   - Mínimo 12 caracteres
   - Requisitos de complejidad
   - Verificación contra contraseñas comunes
   - Historial de contraseñas

2. **Rate Limiting**
   - Login: 5 intentos por 15 minutos
   - Registro: 3 por hora
   - API general: 1000 por hora

3. **Sesiones**
   - Máximo 5 sesiones concurrentes
   - Detección de nuevos dispositivos
   - Alertas por ubicación sospechosa

4. **Tokens**
   - Access tokens: 15 minutos
   - Refresh tokens: 7 días con rotación
   - Blacklist de tokens revocados

5. **Auditoría**
   - Logs de todos los eventos de seguridad
   - Alertas por actividad sospechosa

## Testing

```bash
# Ejecutar todos los tests
make test

# Tests con cobertura
make test-coverage

# Tests de seguridad específicos
go test ./internal/security/... -v
```

## Desarrollo

```bash
# Ejecutar con hot reload
make dev

# Verificar código
make lint

# Formatear código
make fmt

# Análisis de seguridad
make sec
```

## Producción

### Recomendaciones

1. **Variables de Entorno**
   - Usar secrets manager (AWS Secrets Manager, Vault)
   - Nunca commitear credenciales

2. **Base de Datos**
   - Usar SSL/TLS
   - Backups automáticos
   - Replicación

3. **Redis**
   - Configurar contraseña
   - Usar SSL/TLS
   - Persistencia configurada

4. **Monitoreo**
   - Prometheus para métricas
   - ELK Stack para logs
   - Alertas configuradas

### Despliegue

```dockerfile
# Dockerfile para producción
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY . .
RUN CGO_ENABLED=0 go build -o auth-system ./cmd/server

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/auth-system .
EXPOSE 8080
CMD ["./auth-system"]
```

## Contribuir

1. Fork el proyecto
2. Crear feature branch (`git checkout -b feature/amazing`)
3. Commit cambios (`git commit -m 'Add amazing feature'`)
4. Push al branch (`git push origin feature/amazing`)
5. Abrir Pull Request

## Licencia

Este proyecto está bajo la licencia MIT.