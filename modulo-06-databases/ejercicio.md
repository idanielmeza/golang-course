# Ejercicio: Sistema de Blog con Base de Datos

## Objetivo

Desarrollar un sistema de blog completo que implemente todas las técnicas de manejo de bases de datos aprendidas: SQL directo, GORM, migraciones, transacciones, optimización de consultas y patrones de diseño.

## Requisitos del Proyecto

### 1. Modelo de Dominio

El sistema debe manejar las siguientes entidades:

```go
// Author - Usuario que escribe posts
type Author struct {
    ID          uint
    Username    string   // único
    Email       string   // único
    Bio         string
    AvatarURL   string
    Posts       []Post
    Comments    []Comment
    CreatedAt   time.Time
    UpdatedAt   time.Time
}

// Post - Artículo del blog
type Post struct {
    ID            uint
    Title         string
    Slug          string    // único, generado desde título
    Content       string    // Markdown
    Excerpt       string    // Resumen
    CoverImage    string
    Published     bool
    PublishedAt   *time.Time
    ViewCount     int
    AuthorID      uint
    Author        Author
    CategoryID    uint
    Category      Category
    Tags          []Tag
    Comments      []Comment
    CreatedAt     time.Time
    UpdatedAt     time.Time
}

// Category - Categoría de posts
type Category struct {
    ID          uint
    Name        string   // único
    Slug        string   // único
    Description string
    Posts       []Post
    ParentID    *uint    // Para categorías jerárquicas
    Parent      *Category
    Children    []Category
}

// Tag - Etiqueta para posts
type Tag struct {
    ID    uint
    Name  string   // único
    Slug  string   // único
    Posts []Post
}

// Comment - Comentario en posts
type Comment struct {
    ID         uint
    Content    string
    AuthorID   uint
    Author     Author
    PostID     uint
    Post       Post
    ParentID   *uint     // Para comentarios anidados
    Parent     *Comment
    Replies    []Comment
    IsApproved bool
    CreatedAt  time.Time
    UpdatedAt  time.Time
}

// PostView - Registro de vistas
type PostView struct {
    ID        uint
    PostID    uint
    IPAddress string
    UserAgent string
    ViewedAt  time.Time
}

// Subscription - Suscripción a newsletter
type Subscription struct {
    ID           uint
    Email        string   // único
    IsActive     bool
    ConfirmToken string
    ConfirmedAt  *time.Time
    CreatedAt    time.Time
}
```

### 2. Funcionalidades Requeridas

#### 2.1 Gestión de Contenido

1. **CRUD de Authors**
   - Registro con validación de email único
   - Actualización de perfil
   - Soft delete

2. **CRUD de Posts**
   - Crear borrador
   - Publicar (con fecha de publicación)
   - Actualizar (mantener historial de versiones)
   - Generar slug automático
   - Soft delete

3. **Categorías y Tags**
   - Gestión de categorías jerárquicas
   - Asignación múltiple de tags
   - Auto-completado de tags existentes

4. **Comentarios**
   - Comentarios anidados (máximo 3 niveles)
   - Moderación (aprobar/rechazar)
   - Anti-spam básico

#### 2.2 Funcionalidades Avanzadas

1. **Búsqueda y Filtrado**
   - Búsqueda full-text en posts
   - Filtrar por categoría, tag, autor, fecha
   - Ordenamiento múltiple

2. **Estadísticas**
   - Posts más vistos
   - Autores más activos
   - Tags populares
   - Tendencias por período

3. **Suscripciones**
   - Registro con confirmación por email
   - Envío de newsletter con últimos posts

4. **Performance**
   - Cache de consultas frecuentes
   - Índices optimizados
   - Paginación eficiente

### 3. Requerimientos Técnicos

#### 3.1 Base de Datos

- PostgreSQL como base de datos principal
- Redis para caché (opcional)
- Soporte para múltiples drivers (PostgreSQL, MySQL, SQLite)

#### 3.2 Implementaciones Requeridas

1. **Repository Pattern**
   - Interfaz genérica
   - Implementación con SQL directo
   - Implementación con GORM
   - Posibilidad de cambiar entre implementaciones

2. **Migraciones**
   - Sistema de migraciones versionadas
   - Migraciones up/down
   - Seeders para datos de prueba

3. **Transacciones**
   - Crear post con tags en transacción
   - Actualizar estadísticas atómicamente
   - Rollback en caso de error

4. **Optimizaciones**
   - Prepared statements para consultas frecuentes
   - Bulk inserts para importación
   - Query builders para consultas complejas
   - Índices apropiados

### 4. Estructura del Proyecto

```
blog-system/
├── cmd/
│   ├── api/
│   │   └── main.go
│   └── migrate/
│       └── main.go
├── internal/
│   ├── config/
│   │   └── config.go
│   ├── domain/
│   │   ├── author.go
│   │   ├── post.go
│   │   ├── category.go
│   │   ├── tag.go
│   │   ├── comment.go
│   │   └── stats.go
│   ├── repository/
│   │   ├── interfaces.go
│   │   ├── sql/
│   │   │   ├── author.go
│   │   │   ├── post.go
│   │   │   └── ...
│   │   └── gorm/
│   │       ├── author.go
│   │       ├── post.go
│   │       └── ...
│   ├── service/
│   │   ├── author.go
│   │   ├── post.go
│   │   ├── search.go
│   │   └── stats.go
│   ├── handler/
│   │   └── ...
│   └── database/
│       ├── connection.go
│       ├── migrations.go
│       └── seeder.go
├── migrations/
│   ├── 001_create_authors.sql
│   ├── 002_create_posts.sql
│   └── ...
├── pkg/
│   ├── cache/
│   ├── slug/
│   └── markdown/
├── scripts/
│   └── seed.sql
├── docker-compose.yml
├── Makefile
└── go.mod
```

### 5. Ejemplos de Implementación

#### 5.1 Repository Interface

```go
type PostRepository interface {
    Create(ctx context.Context, post *domain.Post) error
    GetByID(ctx context.Context, id uint) (*domain.Post, error)
    GetBySlug(ctx context.Context, slug string) (*domain.Post, error)
    List(ctx context.Context, filter PostFilter) ([]*domain.Post, int, error)
    Update(ctx context.Context, post *domain.Post) error
    Delete(ctx context.Context, id uint) error
    
    // Métodos específicos
    IncrementViewCount(ctx context.Context, id uint) error
    GetPopular(ctx context.Context, limit int) ([]*domain.Post, error)
    GetByAuthor(ctx context.Context, authorID uint, filter PostFilter) ([]*domain.Post, int, error)
    GetByCategory(ctx context.Context, categoryID uint, filter PostFilter) ([]*domain.Post, int, error)
    GetByTag(ctx context.Context, tagSlug string, filter PostFilter) ([]*domain.Post, int, error)
    Search(ctx context.Context, query string, filter PostFilter) ([]*domain.Post, int, error)
}

type PostFilter struct {
    Published   *bool
    AuthorID    *uint
    CategoryID  *uint
    TagIDs      []uint
    StartDate   *time.Time
    EndDate     *time.Time
    OrderBy     string
    Order       string // ASC or DESC
    Limit       int
    Offset      int
}
```

#### 5.2 Consultas Complejas

```sql
-- Obtener posts con información relacionada
SELECT 
    p.id, p.title, p.slug, p.excerpt, p.view_count, p.published_at,
    a.id as author_id, a.username as author_name,
    c.id as category_id, c.name as category_name,
    COUNT(DISTINCT cm.id) as comment_count,
    STRING_AGG(DISTINCT t.name, ',') as tags
FROM posts p
INNER JOIN authors a ON p.author_id = a.id
INNER JOIN categories c ON p.category_id = c.id
LEFT JOIN comments cm ON cm.post_id = p.id AND cm.is_approved = true
LEFT JOIN post_tags pt ON pt.post_id = p.id
LEFT JOIN tags t ON t.id = pt.tag_id
WHERE p.published = true 
    AND p.deleted_at IS NULL
GROUP BY p.id, a.id, c.id
ORDER BY p.published_at DESC
LIMIT $1 OFFSET $2;

-- Estadísticas por período
SELECT 
    DATE_TRUNC('month', p.published_at) as month,
    COUNT(*) as post_count,
    SUM(p.view_count) as total_views,
    COUNT(DISTINCT p.author_id) as active_authors
FROM posts p
WHERE p.published = true 
    AND p.published_at >= $1 
    AND p.published_at <= $2
GROUP BY DATE_TRUNC('month', p.published_at)
ORDER BY month DESC;
```

### 6. Criterios de Evaluación

1. **Diseño de Base de Datos** (20%)
   - Esquema normalizado
   - Índices apropiados
   - Constraints y validaciones

2. **Implementación de Repositories** (25%)
   - Código limpio y reutilizable
   - Manejo correcto de errores
   - Uso eficiente de recursos

3. **Features Avanzadas** (25%)
   - Búsqueda full-text funcional
   - Estadísticas precisas
   - Cache implementado correctamente

4. **Performance** (15%)
   - Consultas optimizadas
   - Uso de prepared statements
   - Paginación eficiente

5. **Testing** (15%)
   - Tests unitarios de repositories
   - Tests de integración
   - Benchmarks de consultas críticas

### 7. Funcionalidades Extra (Opcionales)

1. **Versionado de Posts**
   - Guardar historial de cambios
   - Posibilidad de revertir versiones
   - Diff entre versiones

2. **Sistema de Likes/Reactions**
   - Reacciones en posts y comentarios
   - Evitar duplicados por usuario

3. **RSS Feed**
   - Generar feed RSS de posts
   - Feed por categoría/tag/autor

4. **Importación/Exportación**
   - Importar posts desde Markdown
   - Exportar a diferentes formatos
   - Migración desde otros blogs

5. **Analytics Avanzado**
   - Tracking de tiempo de lectura
   - Mapas de calor de interacción
   - Fuentes de tráfico

### 8. Entregables

1. **Código fuente** completo y documentado
2. **Esquema de base de datos** con diagrama ER
3. **Migraciones** funcionales up/down
4. **Seeds** con datos de ejemplo
5. **API REST** para todas las operaciones
6. **Tests** con mínimo 70% cobertura
7. **Documentación** de instalación y API
8. **Benchmarks** de operaciones críticas

### 9. Datos de Prueba

Crear seeders que generen:
- 10 autores
- 100 posts (80% publicados)
- 20 categorías (con jerarquía)
- 50 tags
- 500 comentarios
- 1000 vistas simuladas

### 10. Métricas de Performance Esperadas

- Listar posts con paginación: < 50ms
- Búsqueda full-text: < 100ms
- Estadísticas mensuales: < 200ms
- Crear post con tags: < 100ms
- Cargar post con comentarios: < 75ms

## Recursos Recomendados

- [PostgreSQL Performance](https://www.postgresql.org/docs/current/performance-tips.html)
- [GORM Advanced Query](https://gorm.io/docs/advanced_query.html)
- [Database Indexing](https://use-the-index-luke.com/)
- [Go Database Best Practices](https://www.alexedwards.net/blog/organising-database-access)

## Tiempo Estimado

- Implementación básica: 20-25 horas
- Funcionalidades completas: 35-40 horas
- Con extras: 50+ horas

¡Éxito con la implementación!