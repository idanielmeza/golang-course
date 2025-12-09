# Task Management API

API REST completa para gestión de tareas implementando las mejores prácticas de Go.

## Características

- 🔐 Autenticación JWT con refresh tokens
- 🛡️ Autorización basada en roles (admin/user)
- ⚡ Rate limiting por IP
- 🔍 Validación completa de datos
- 📝 Logging estructurado
- 🌐 CORS configurado
- 🔄 Middleware modular
- 📊 Estadísticas de tareas
- 🧪 Testing unitario e integración

## Instalación

```bash
# Clonar el repositorio
git clone <repository-url>
cd task-api

# Instalar dependencias
make deps

# Copiar archivo de configuración
cp .env.example .env

# Ejecutar la aplicación
make run
```

## Configuración

Edita el archivo `.env` con tu configuración:

```env
PORT=8080
ENV=development
JWT_SECRET=tu-secret-key-aqui
JWT_EXPIRY=24h
JWT_REFRESH_EXPIRY=168h
RATE_LIMIT_REQUESTS=100
RATE_LIMIT_WINDOW=1m
```

## Uso

### Autenticación

#### Registro
```bash
POST /api/v1/auth/register
{
    "name": "John Doe",
    "email": "john@example.com",
    "password": "SecureP@ss123"
}
```

#### Login
```bash
POST /api/v1/auth/login
{
    "email": "john@example.com",
    "password": "SecureP@ss123"
}
```

### Tareas

#### Crear tarea
```bash
POST /api/v1/tasks
Authorization: Bearer <token>
{
    "title": "Nueva tarea",
    "description": "Descripción de la tarea",
    "priority": "high",
    "due_date": "2024-12-31T23:59:59Z",
    "tags": ["backend", "api"]
}
```

#### Listar tareas con filtros
```bash
GET /api/v1/tasks?status=pending&priority=high&page=1&per_page=20
Authorization: Bearer <token>
```

## Arquitectura

```
task-api/
├── cmd/api/          # Punto de entrada
├── internal/         # Código privado de la aplicación
│   ├── config/       # Configuración
│   ├── domain/       # Modelos de dominio
│   ├── handler/      # Handlers HTTP
│   ├── middleware/   # Middleware HTTP
│   ├── repository/   # Capa de datos
│   ├── service/      # Lógica de negocio
│   └── validator/    # Validación
├── pkg/              # Código reutilizable
│   ├── auth/         # JWT manager
│   └── response/     # Helpers de respuesta
└── docs/             # Documentación
```

## Desarrollo

```bash
# Ejecutar con hot reload
make dev

# Ejecutar tests
make test

# Verificar código
make lint

# Formatear código
make fmt

# Construir binario
make build
```

## Testing

La aplicación incluye tests unitarios y de integración:

```bash
# Tests unitarios
go test ./internal/service/...

# Tests de integración
go test ./test/integration/...

# Cobertura
go test -cover ./...
```

## API Endpoints

### Autenticación
- `POST /api/v1/auth/register` - Registro
- `POST /api/v1/auth/login` - Login
- `POST /api/v1/auth/refresh` - Refresh token
- `POST /api/v1/auth/logout` - Logout

### Usuarios
- `GET /api/v1/users` - Listar usuarios (admin)
- `GET /api/v1/users/me` - Perfil actual
- `GET /api/v1/users/:id` - Obtener usuario
- `PUT /api/v1/users/:id` - Actualizar usuario
- `DELETE /api/v1/users/:id` - Eliminar usuario (admin)

### Tareas
- `GET /api/v1/tasks` - Listar tareas
- `POST /api/v1/tasks` - Crear tarea
- `GET /api/v1/tasks/:id` - Obtener tarea
- `PUT /api/v1/tasks/:id` - Actualizar tarea
- `DELETE /api/v1/tasks/:id` - Eliminar tarea
- `PATCH /api/v1/tasks/:id/status` - Cambiar estado
- `POST /api/v1/tasks/:id/assign` - Asignar tarea

### Comentarios
- `GET /api/v1/tasks/:taskId/comments` - Listar comentarios
- `POST /api/v1/tasks/:taskId/comments` - Crear comentario
- `DELETE /api/v1/comments/:id` - Eliminar comentario

### Estadísticas
- `GET /api/v1/stats/overview` - Estadísticas generales
- `GET /api/v1/stats/user/:userId` - Estadísticas de usuario

## Seguridad

- Autenticación JWT con tokens de acceso y refresh
- Contraseñas hasheadas con bcrypt
- Rate limiting para prevenir abuso
- CORS configurado
- Validación exhaustiva de inputs
- Sanitización de datos

## Contribuir

1. Fork el proyecto
2. Crea tu feature branch (`git checkout -b feature/AmazingFeature`)
3. Commit tus cambios (`git commit -m 'Add some AmazingFeature'`)
4. Push al branch (`git push origin feature/AmazingFeature`)
5. Abre un Pull Request

## Licencia

Este proyecto está bajo la licencia MIT.