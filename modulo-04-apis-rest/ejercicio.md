# Ejercicio: API REST de Gestión de Tareas

## Objetivo

Construir una API REST completa para un sistema de gestión de tareas (Task Management) que implemente todas las mejores prácticas aprendidas en el módulo: routing avanzado, middleware, validación, manejo de errores y documentación.

## Requisitos del Proyecto

### 1. Modelo de Datos

```go
// Task representa una tarea en el sistema
type Task struct {
    ID          string    `json:"id"`
    Title       string    `json:"title"`
    Description string    `json:"description"`
    Status      string    `json:"status"` // pending, in_progress, completed, cancelled
    Priority    string    `json:"priority"` // low, medium, high, urgent
    DueDate     *time.Time `json:"due_date,omitempty"`
    Tags        []string   `json:"tags"`
    AssigneeID  *string    `json:"assignee_id,omitempty"`
    CreatedAt   time.Time  `json:"created_at"`
    UpdatedAt   time.Time  `json:"updated_at"`
    CreatedBy   string     `json:"created_by"`
}

// User representa un usuario del sistema
type User struct {
    ID        string    `json:"id"`
    Name      string    `json:"name"`
    Email     string    `json:"email"`
    Role      string    `json:"role"` // admin, user
    Active    bool      `json:"active"`
    CreatedAt time.Time `json:"created_at"`
}

// Comment representa un comentario en una tarea
type Comment struct {
    ID        string    `json:"id"`
    TaskID    string    `json:"task_id"`
    UserID    string    `json:"user_id"`
    Content   string    `json:"content"`
    CreatedAt time.Time `json:"created_at"`
}
```

### 2. Endpoints Requeridos

#### Autenticación
- `POST /api/v1/auth/register` - Registro de usuarios
- `POST /api/v1/auth/login` - Login
- `POST /api/v1/auth/logout` - Logout
- `POST /api/v1/auth/refresh` - Refresh token

#### Usuarios
- `GET /api/v1/users` - Listar usuarios (admin)
- `GET /api/v1/users/:id` - Obtener usuario
- `PUT /api/v1/users/:id` - Actualizar usuario
- `DELETE /api/v1/users/:id` - Eliminar usuario (admin)
- `GET /api/v1/users/me` - Perfil del usuario actual

#### Tareas
- `GET /api/v1/tasks` - Listar tareas con filtros
- `POST /api/v1/tasks` - Crear tarea
- `GET /api/v1/tasks/:id` - Obtener tarea
- `PUT /api/v1/tasks/:id` - Actualizar tarea
- `DELETE /api/v1/tasks/:id` - Eliminar tarea
- `PATCH /api/v1/tasks/:id/status` - Cambiar estado
- `POST /api/v1/tasks/:id/assign` - Asignar tarea

#### Comentarios
- `GET /api/v1/tasks/:taskId/comments` - Listar comentarios
- `POST /api/v1/tasks/:taskId/comments` - Crear comentario
- `DELETE /api/v1/comments/:id` - Eliminar comentario

#### Estadísticas
- `GET /api/v1/stats/overview` - Estadísticas generales
- `GET /api/v1/stats/user/:userId` - Estadísticas por usuario

### 3. Funcionalidades Requeridas

#### Middleware
1. **Autenticación**: Verificar tokens JWT
2. **Autorización**: Control de acceso basado en roles
3. **Rate Limiting**: Límite de 100 requests por minuto por IP
4. **CORS**: Configuración para permitir frontend
5. **Request ID**: Generar ID único para cada request
6. **Logging**: Log estructurado de todas las peticiones
7. **Recovery**: Manejo de panics

#### Validación
1. Validar todos los inputs según las reglas de negocio
2. Emails válidos y únicos
3. Fechas de vencimiento futuras
4. Estados y prioridades válidas
5. Longitud de campos (título max 200, descripción max 1000)

#### Filtros y Búsqueda
1. Filtrar tareas por: status, priority, assignee, tags, fecha
2. Búsqueda por texto en título y descripción
3. Ordenamiento por: created_at, due_date, priority
4. Paginación con metadatos

#### Manejo de Errores
1. Respuestas consistentes con códigos de error
2. Mensajes descriptivos para el usuario
3. Logging de errores internos
4. Problem Details para errores de validación

### 4. Estructura del Proyecto

```
task-api/
├── cmd/
│   └── api/
│       └── main.go
├── internal/
│   ├── config/
│   │   └── config.go
│   ├── domain/
│   │   ├── task.go
│   │   ├── user.go
│   │   └── comment.go
│   ├── handler/
│   │   ├── auth.go
│   │   ├── task.go
│   │   ├── user.go
│   │   ├── comment.go
│   │   └── stats.go
│   ├── middleware/
│   │   ├── auth.go
│   │   ├── cors.go
│   │   ├── logger.go
│   │   ├── ratelimit.go
│   │   └── recover.go
│   ├── repository/
│   │   ├── interfaces.go
│   │   ├── task.go
│   │   ├── user.go
│   │   └── comment.go
│   ├── service/
│   │   ├── auth.go
│   │   ├── task.go
│   │   ├── user.go
│   │   └── stats.go
│   ├── validator/
│   │   └── validator.go
│   └── errors/
│       └── errors.go
├── pkg/
│   ├── auth/
│   │   └── jwt.go
│   ├── response/
│   │   └── response.go
│   └── database/
│       └── database.go
├── migrations/
├── docs/
│   └── api.md
├── Makefile
├── docker-compose.yml
├── .env.example
├── go.mod
└── go.sum
```

### 5. Criterios de Evaluación

1. **Diseño de API RESTful** (20%)
   - Uso correcto de métodos HTTP
   - URLs descriptivas y consistentes
   - Respuestas estructuradas

2. **Implementación de Middleware** (20%)
   - Middleware reutilizable y modular
   - Orden correcto de ejecución
   - Manejo de contexto

3. **Validación y Errores** (20%)
   - Validación completa de inputs
   - Manejo consistente de errores
   - Mensajes descriptivos

4. **Funcionalidades Avanzadas** (20%)
   - Paginación eficiente
   - Filtros y búsqueda flexibles
   - Rate limiting funcional

5. **Calidad del Código** (20%)
   - Organización y estructura
   - Testing (mínimo 70% cobertura)
   - Documentación

### 6. Extras Opcionales

1. **Swagger/OpenAPI**: Documentación automática
2. **Websockets**: Notificaciones en tiempo real
3. **Cache**: Redis para mejorar performance
4. **Métricas**: Prometheus para monitoreo
5. **Docker**: Containerización completa
6. **CI/CD**: GitHub Actions para testing

### 7. Entregables

1. **Código fuente** completo con estructura definida
2. **README.md** con instrucciones de instalación y uso
3. **Documentación de API** (puede ser en Postman o Swagger)
4. **Tests** unitarios y de integración
5. **Makefile** con comandos útiles
6. **docker-compose.yml** para levantar el ambiente

### 8. Hints de Implementación

1. Usa chi router para el routing
2. Implementa un sistema de respuestas consistente
3. Crea tipos de error personalizados
4. Usa interfaces para los repositorios
5. Implementa un logger estructurado
6. Maneja correctamente el contexto
7. Usa transacciones para operaciones complejas
8. Implementa soft delete para las tareas

### 9. Ejemplo de Requests/Responses

#### Crear Tarea
```bash
POST /api/v1/tasks
Authorization: Bearer <token>
Content-Type: application/json

{
    "title": "Implementar nueva feature",
    "description": "Desarrollar el módulo de reportes",
    "priority": "high",
    "due_date": "2024-12-31T23:59:59Z",
    "tags": ["backend", "reports"],
    "assignee_id": "user-123"
}

Response:
{
    "success": true,
    "data": {
        "id": "task-456",
        "title": "Implementar nueva feature",
        "description": "Desarrollar el módulo de reportes",
        "status": "pending",
        "priority": "high",
        "due_date": "2024-12-31T23:59:59Z",
        "tags": ["backend", "reports"],
        "assignee_id": "user-123",
        "created_at": "2024-01-15T10:30:00Z",
        "updated_at": "2024-01-15T10:30:00Z",
        "created_by": "user-789"
    }
}
```

#### Listar Tareas con Filtros
```bash
GET /api/v1/tasks?status=in_progress&priority=high&page=1&per_page=20&sort=-created_at
Authorization: Bearer <token>

Response:
{
    "success": true,
    "data": [
        {
            "id": "task-123",
            "title": "Fix critical bug",
            "status": "in_progress",
            "priority": "high",
            // ... más campos
        }
    ],
    "meta": {
        "page": 1,
        "per_page": 20,
        "total": 45,
        "total_pages": 3
    }
}
```

## Tiempo Estimado

- **Implementación básica**: 8-10 horas
- **Funcionalidades completas**: 15-20 horas
- **Con extras**: 25-30 horas

## Recursos Recomendados

- [Chi Router Examples](https://github.com/go-chi/chi/tree/master/_examples)
- [JWT-Go](https://github.com/golang-jwt/jwt)
- [GORM](https://gorm.io/) (opcional para ORM)
- [Validator](https://github.com/go-playground/validator)
- [Postman](https://www.postman.com/) para testing

¡Buena suerte con la implementación!