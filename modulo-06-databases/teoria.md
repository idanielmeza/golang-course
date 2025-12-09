# Módulo 6: Bases de Datos y ORM

## Introducción

En este módulo aprenderemos a trabajar con bases de datos en Go, desde el uso directo del paquete `database/sql` hasta ORMs avanzados como GORM. Cubriremos migraciones, transacciones, optimización de consultas y patrones de diseño para el acceso a datos.

## 1. database/sql - Fundamentos

### 1.1 Conexión y Configuración

```go
package main

import (
    "database/sql"
    "fmt"
    "log"
    "time"
    
    _ "github.com/lib/pq"        // PostgreSQL
    _ "github.com/go-sql-driver/mysql" // MySQL
)

// DatabaseConfig holds database configuration
type DatabaseConfig struct {
    Driver          string
    DSN             string
    MaxOpenConns    int
    MaxIdleConns    int
    ConnMaxLifetime time.Duration
    ConnMaxIdleTime time.Duration
}

// NewDB creates a new database connection
func NewDB(config DatabaseConfig) (*sql.DB, error) {
    db, err := sql.Open(config.Driver, config.DSN)
    if err != nil {
        return nil, fmt.Errorf("open database: %w", err)
    }
    
    // Configure connection pool
    db.SetMaxOpenConns(config.MaxOpenConns)
    db.SetMaxIdleConns(config.MaxIdleConns)
    db.SetConnMaxLifetime(config.ConnMaxLifetime)
    db.SetConnMaxIdleTime(config.ConnMaxIdleTime)
    
    // Verify connection
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    
    if err := db.PingContext(ctx); err != nil {
        return nil, fmt.Errorf("ping database: %w", err)
    }
    
    return db, nil
}

// Example: PostgreSQL connection
func connectPostgreSQL() (*sql.DB, error) {
    config := DatabaseConfig{
        Driver:          "postgres",
        DSN:             "host=localhost user=dbuser dbname=mydb sslmode=disable password=dbpass",
        MaxOpenConns:    25,
        MaxIdleConns:    5,
        ConnMaxLifetime: 5 * time.Minute,
        ConnMaxIdleTime: 10 * time.Minute,
    }
    
    return NewDB(config)
}

// Connection with retry logic
func NewDBWithRetry(config DatabaseConfig, maxRetries int) (*sql.DB, error) {
    var db *sql.DB
    var err error
    
    for i := 0; i < maxRetries; i++ {
        db, err = NewDB(config)
        if err == nil {
            return db, nil
        }
        
        log.Printf("Failed to connect to database (attempt %d/%d): %v", i+1, maxRetries, err)
        
        if i < maxRetries-1 {
            time.Sleep(time.Duration(i+1) * time.Second)
        }
    }
    
    return nil, fmt.Errorf("failed to connect after %d attempts: %w", maxRetries, err)
}
```

### 1.2 Operaciones CRUD Básicas

```go
// User model
type User struct {
    ID        int64     `db:"id"`
    Username  string    `db:"username"`
    Email     string    `db:"email"`
    CreatedAt time.Time `db:"created_at"`
    UpdatedAt time.Time `db:"updated_at"`
}

// UserRepository handles user database operations
type UserRepository struct {
    db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
    return &UserRepository{db: db}
}

// Create inserts a new user
func (r *UserRepository) Create(ctx context.Context, user *User) error {
    query := `
        INSERT INTO users (username, email, created_at, updated_at)
        VALUES ($1, $2, $3, $4)
        RETURNING id`
    
    user.CreatedAt = time.Now()
    user.UpdatedAt = time.Now()
    
    err := r.db.QueryRowContext(
        ctx,
        query,
        user.Username,
        user.Email,
        user.CreatedAt,
        user.UpdatedAt,
    ).Scan(&user.ID)
    
    if err != nil {
        return fmt.Errorf("insert user: %w", err)
    }
    
    return nil
}

// GetByID retrieves a user by ID
func (r *UserRepository) GetByID(ctx context.Context, id int64) (*User, error) {
    query := `
        SELECT id, username, email, created_at, updated_at
        FROM users
        WHERE id = $1`
    
    var user User
    err := r.db.QueryRowContext(ctx, query, id).Scan(
        &user.ID,
        &user.Username,
        &user.Email,
        &user.CreatedAt,
        &user.UpdatedAt,
    )
    
    if err == sql.ErrNoRows {
        return nil, ErrUserNotFound
    }
    if err != nil {
        return nil, fmt.Errorf("get user: %w", err)
    }
    
    return &user, nil
}

// Update modifies an existing user
func (r *UserRepository) Update(ctx context.Context, user *User) error {
    query := `
        UPDATE users
        SET username = $2, email = $3, updated_at = $4
        WHERE id = $1`
    
    user.UpdatedAt = time.Now()
    
    result, err := r.db.ExecContext(
        ctx,
        query,
        user.ID,
        user.Username,
        user.Email,
        user.UpdatedAt,
    )
    
    if err != nil {
        return fmt.Errorf("update user: %w", err)
    }
    
    rowsAffected, err := result.RowsAffected()
    if err != nil {
        return fmt.Errorf("get rows affected: %w", err)
    }
    
    if rowsAffected == 0 {
        return ErrUserNotFound
    }
    
    return nil
}

// Delete removes a user
func (r *UserRepository) Delete(ctx context.Context, id int64) error {
    query := `DELETE FROM users WHERE id = $1`
    
    result, err := r.db.ExecContext(ctx, query, id)
    if err != nil {
        return fmt.Errorf("delete user: %w", err)
    }
    
    rowsAffected, err := result.RowsAffected()
    if err != nil {
        return fmt.Errorf("get rows affected: %w", err)
    }
    
    if rowsAffected == 0 {
        return ErrUserNotFound
    }
    
    return nil
}

// List retrieves multiple users with pagination
func (r *UserRepository) List(ctx context.Context, offset, limit int) ([]*User, error) {
    query := `
        SELECT id, username, email, created_at, updated_at
        FROM users
        ORDER BY created_at DESC
        LIMIT $1 OFFSET $2`
    
    rows, err := r.db.QueryContext(ctx, query, limit, offset)
    if err != nil {
        return nil, fmt.Errorf("list users: %w", err)
    }
    defer rows.Close()
    
    var users []*User
    for rows.Next() {
        var user User
        err := rows.Scan(
            &user.ID,
            &user.Username,
            &user.Email,
            &user.CreatedAt,
            &user.UpdatedAt,
        )
        if err != nil {
            return nil, fmt.Errorf("scan user: %w", err)
        }
        users = append(users, &user)
    }
    
    if err := rows.Err(); err != nil {
        return nil, fmt.Errorf("rows error: %w", err)
    }
    
    return users, nil
}
```

### 1.3 Prepared Statements

```go
// PreparedStatements manages prepared statements
type PreparedStatements struct {
    getUserByID    *sql.Stmt
    getUserByEmail *sql.Stmt
    createUser     *sql.Stmt
    updateUser     *sql.Stmt
}

// PrepareSta tements prepares all statements
func PrepareStatements(db *sql.DB) (*PreparedStatements, error) {
    ps := &PreparedStatements{}
    
    var err error
    
    // Prepare get user by ID
    ps.getUserByID, err = db.Prepare(`
        SELECT id, username, email, created_at, updated_at
        FROM users WHERE id = $1`)
    if err != nil {
        return nil, fmt.Errorf("prepare getUserByID: %w", err)
    }
    
    // Prepare get user by email
    ps.getUserByEmail, err = db.Prepare(`
        SELECT id, username, email, created_at, updated_at
        FROM users WHERE email = $1`)
    if err != nil {
        return nil, fmt.Errorf("prepare getUserByEmail: %w", err)
    }
    
    // Prepare create user
    ps.createUser, err = db.Prepare(`
        INSERT INTO users (username, email, created_at, updated_at)
        VALUES ($1, $2, $3, $4) RETURNING id`)
    if err != nil {
        return nil, fmt.Errorf("prepare createUser: %w", err)
    }
    
    // Prepare update user
    ps.updateUser, err = db.Prepare(`
        UPDATE users SET username = $2, email = $3, updated_at = $4
        WHERE id = $1`)
    if err != nil {
        return nil, fmt.Errorf("prepare updateUser: %w", err)
    }
    
    return ps, nil
}

// Close closes all prepared statements
func (ps *PreparedStatements) Close() error {
    var errs []error
    
    if err := ps.getUserByID.Close(); err != nil {
        errs = append(errs, err)
    }
    if err := ps.getUserByEmail.Close(); err != nil {
        errs = append(errs, err)
    }
    if err := ps.createUser.Close(); err != nil {
        errs = append(errs, err)
    }
    if err := ps.updateUser.Close(); err != nil {
        errs = append(errs, err)
    }
    
    if len(errs) > 0 {
        return fmt.Errorf("close prepared statements: %v", errs)
    }
    
    return nil
}

// Repository using prepared statements
type OptimizedUserRepository struct {
    db    *sql.DB
    stmts *PreparedStatements
}

func NewOptimizedUserRepository(db *sql.DB) (*OptimizedUserRepository, error) {
    stmts, err := PrepareStatements(db)
    if err != nil {
        return nil, err
    }
    
    return &OptimizedUserRepository{
        db:    db,
        stmts: stmts,
    }, nil
}

func (r *OptimizedUserRepository) GetByEmail(ctx context.Context, email string) (*User, error) {
    var user User
    err := r.stmts.getUserByEmail.QueryRowContext(ctx, email).Scan(
        &user.ID,
        &user.Username,
        &user.Email,
        &user.CreatedAt,
        &user.UpdatedAt,
    )
    
    if err == sql.ErrNoRows {
        return nil, ErrUserNotFound
    }
    if err != nil {
        return nil, fmt.Errorf("get user by email: %w", err)
    }
    
    return &user, nil
}
```

## 2. Transacciones

### 2.1 Transacciones Básicas

```go
// TransferMoney demonstrates a transaction example
func (r *AccountRepository) TransferMoney(ctx context.Context, fromID, toID int64, amount decimal.Decimal) error {
    // Start transaction
    tx, err := r.db.BeginTx(ctx, nil)
    if err != nil {
        return fmt.Errorf("begin transaction: %w", err)
    }
    
    // Ensure transaction is handled
    defer func() {
        if err != nil {
            tx.Rollback()
        }
    }()
    
    // Lock and check sender balance
    var senderBalance decimal.Decimal
    err = tx.QueryRowContext(ctx, 
        `SELECT balance FROM accounts WHERE id = $1 FOR UPDATE`,
        fromID,
    ).Scan(&senderBalance)
    
    if err != nil {
        return fmt.Errorf("get sender balance: %w", err)
    }
    
    if senderBalance.LessThan(amount) {
        return ErrInsufficientFunds
    }
    
    // Deduct from sender
    _, err = tx.ExecContext(ctx,
        `UPDATE accounts SET balance = balance - $2 WHERE id = $1`,
        fromID, amount,
    )
    if err != nil {
        return fmt.Errorf("update sender balance: %w", err)
    }
    
    // Add to receiver
    _, err = tx.ExecContext(ctx,
        `UPDATE accounts SET balance = balance + $2 WHERE id = $1`,
        toID, amount,
    )
    if err != nil {
        return fmt.Errorf("update receiver balance: %w", err)
    }
    
    // Record transaction
    _, err = tx.ExecContext(ctx,
        `INSERT INTO transactions (from_account, to_account, amount, created_at)
         VALUES ($1, $2, $3, $4)`,
        fromID, toID, amount, time.Now(),
    )
    if err != nil {
        return fmt.Errorf("insert transaction: %w", err)
    }
    
    // Commit transaction
    if err = tx.Commit(); err != nil {
        return fmt.Errorf("commit transaction: %w", err)
    }
    
    return nil
}

// Transaction helper with automatic rollback
func WithTransaction(ctx context.Context, db *sql.DB, fn func(*sql.Tx) error) error {
    tx, err := db.BeginTx(ctx, nil)
    if err != nil {
        return fmt.Errorf("begin transaction: %w", err)
    }
    
    defer func() {
        if p := recover(); p != nil {
            tx.Rollback()
            panic(p) // Re-throw panic
        } else if err != nil {
            tx.Rollback()
        } else {
            err = tx.Commit()
        }
    }()
    
    err = fn(tx)
    return err
}

// Using transaction helper
func (r *OrderRepository) CreateOrder(ctx context.Context, order *Order) error {
    return WithTransaction(ctx, r.db, func(tx *sql.Tx) error {
        // Insert order
        err := tx.QueryRowContext(ctx,
            `INSERT INTO orders (user_id, total, status, created_at)
             VALUES ($1, $2, $3, $4) RETURNING id`,
            order.UserID, order.Total, order.Status, time.Now(),
        ).Scan(&order.ID)
        
        if err != nil {
            return fmt.Errorf("insert order: %w", err)
        }
        
        // Insert order items
        for _, item := range order.Items {
            _, err = tx.ExecContext(ctx,
                `INSERT INTO order_items (order_id, product_id, quantity, price)
                 VALUES ($1, $2, $3, $4)`,
                order.ID, item.ProductID, item.Quantity, item.Price,
            )
            if err != nil {
                return fmt.Errorf("insert order item: %w", err)
            }
            
            // Update product stock
            _, err = tx.ExecContext(ctx,
                `UPDATE products SET stock = stock - $2 WHERE id = $1`,
                item.ProductID, item.Quantity,
            )
            if err != nil {
                return fmt.Errorf("update product stock: %w", err)
            }
        }
        
        return nil
    })
}
```

### 2.2 Transacciones con Isolation Levels

```go
// Transaction options with isolation levels
func (r *Repository) ExecuteWithIsolation(ctx context.Context, level sql.IsolationLevel, fn func(*sql.Tx) error) error {
    tx, err := r.db.BeginTx(ctx, &sql.TxOptions{
        Isolation: level,
        ReadOnly:  false,
    })
    if err != nil {
        return fmt.Errorf("begin transaction: %w", err)
    }
    
    defer func() {
        if err != nil {
            tx.Rollback()
        }
    }()
    
    if err = fn(tx); err != nil {
        return err
    }
    
    if err = tx.Commit(); err != nil {
        return fmt.Errorf("commit transaction: %w", err)
    }
    
    return nil
}

// Example: Read committed for inventory check
func (r *InventoryRepository) CheckAndReserve(ctx context.Context, productID int64, quantity int) error {
    return r.ExecuteWithIsolation(ctx, sql.LevelReadCommitted, func(tx *sql.Tx) error {
        var available int
        err := tx.QueryRowContext(ctx,
            `SELECT available FROM inventory WHERE product_id = $1`,
            productID,
        ).Scan(&available)
        
        if err != nil {
            return fmt.Errorf("check inventory: %w", err)
        }
        
        if available < quantity {
            return ErrInsufficientStock
        }
        
        _, err = tx.ExecContext(ctx,
            `UPDATE inventory SET available = available - $2, reserved = reserved + $2
             WHERE product_id = $1`,
            productID, quantity,
        )
        
        return err
    })
}

// Example: Serializable for critical operations
func (r *BankingRepository) ProcessTransaction(ctx context.Context, transaction *Transaction) error {
    return r.ExecuteWithIsolation(ctx, sql.LevelSerializable, func(tx *sql.Tx) error {
        // Critical banking operations with highest isolation
        // ...
        return nil
    })
}
```

## 3. GORM - ORM Avanzado

### 3.1 Configuración y Modelos

```go
import (
    "gorm.io/driver/postgres"
    "gorm.io/driver/mysql"
    "gorm.io/gorm"
    "gorm.io/gorm/logger"
)

// GORM configuration
func NewGormDB(dsn string, config *gorm.Config) (*gorm.DB, error) {
    if config == nil {
        config = &gorm.Config{
            Logger: logger.Default.LogMode(logger.Info),
            NowFunc: func() time.Time {
                return time.Now().UTC()
            },
            PrepareStmt: true,
        }
    }
    
    // PostgreSQL
    db, err := gorm.Open(postgres.Open(dsn), config)
    if err != nil {
        return nil, fmt.Errorf("open gorm connection: %w", err)
    }
    
    // Get underlying SQL database to configure
    sqlDB, err := db.DB()
    if err != nil {
        return nil, fmt.Errorf("get sql.DB: %w", err)
    }
    
    // Configure connection pool
    sqlDB.SetMaxIdleConns(10)
    sqlDB.SetMaxOpenConns(100)
    sqlDB.SetConnMaxLifetime(time.Hour)
    
    return db, nil
}

// Base model with common fields
type BaseModel struct {
    ID        uint           `gorm:"primarykey"`
    CreatedAt time.Time      
    UpdatedAt time.Time      
    DeletedAt gorm.DeletedAt `gorm:"index"`
}

// User model with GORM tags
type User struct {
    BaseModel
    Username string         `gorm:"uniqueIndex;not null;size:50"`
    Email    string         `gorm:"uniqueIndex;not null;size:100"`
    Password string         `gorm:"not null"`
    Profile  *Profile       `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
    Posts    []Post         `gorm:"foreignKey:AuthorID"`
    Roles    []Role         `gorm:"many2many:user_roles;"`
}

// Profile model - One-to-One relationship
type Profile struct {
    ID        uint   `gorm:"primarykey"`
    UserID    uint   `gorm:"uniqueIndex"`
    FirstName string `gorm:"size:50"`
    LastName  string `gorm:"size:50"`
    Bio       string `gorm:"type:text"`
    Avatar    string `gorm:"size:255"`
}

// Post model - One-to-Many relationship
type Post struct {
    BaseModel
    Title       string    `gorm:"not null;size:200"`
    Slug        string    `gorm:"uniqueIndex;not null;size:200"`
    Content     string    `gorm:"type:text"`
    Published   bool      `gorm:"default:false;index"`
    PublishedAt *time.Time
    AuthorID    uint
    Author      User      `gorm:"foreignKey:AuthorID"`
    Tags        []Tag     `gorm:"many2many:post_tags;"`
    Comments    []Comment
}

// Comment model - Polymorphic association
type Comment struct {
    BaseModel
    Content       string `gorm:"type:text;not null"`
    CommentableID uint   
    CommentableType string `gorm:"size:50"`
    UserID        uint
    User          User
}

// Tag model - Many-to-Many relationship
type Tag struct {
    ID    uint   `gorm:"primarykey"`
    Name  string `gorm:"uniqueIndex;not null;size:50"`
    Posts []Post `gorm:"many2many:post_tags;"`
}

// Role model for RBAC
type Role struct {
    ID          uint   `gorm:"primarykey"`
    Name        string `gorm:"uniqueIndex;not null;size:50"`
    Description string `gorm:"size:200"`
    Users       []User `gorm:"many2many:user_roles;"`
}
```

### 3.2 Operaciones CRUD con GORM

```go
// UserRepository using GORM
type GormUserRepository struct {
    db *gorm.DB
}

func NewGormUserRepository(db *gorm.DB) *GormUserRepository {
    return &GormUserRepository{db: db}
}

// Create user with associations
func (r *GormUserRepository) Create(user *User) error {
    return r.db.Transaction(func(tx *gorm.DB) error {
        // Create user with profile
        if err := tx.Create(user).Error; err != nil {
            return fmt.Errorf("create user: %w", err)
        }
        
        // Assign default role
        var defaultRole Role
        if err := tx.Where("name = ?", "user").First(&defaultRole).Error; err != nil {
            return fmt.Errorf("find default role: %w", err)
        }
        
        if err := tx.Model(user).Association("Roles").Append(&defaultRole); err != nil {
            return fmt.Errorf("assign default role: %w", err)
        }
        
        return nil
    })
}

// FindByID with preloading
func (r *GormUserRepository) FindByID(id uint) (*User, error) {
    var user User
    err := r.db.Preload("Profile").
        Preload("Roles").
        First(&user, id).Error
    
    if err == gorm.ErrRecordNotFound {
        return nil, ErrUserNotFound
    }
    
    return &user, err
}

// FindByEmail with selective loading
func (r *GormUserRepository) FindByEmail(email string) (*User, error) {
    var user User
    err := r.db.Where("email = ?", email).
        Preload("Roles", "name IN ?", []string{"admin", "moderator"}).
        First(&user).Error
    
    return &user, err
}

// Update with selected fields
func (r *GormUserRepository) Update(id uint, updates map[string]interface{}) error {
    result := r.db.Model(&User{}).Where("id = ?", id).Updates(updates)
    
    if result.Error != nil {
        return fmt.Errorf("update user: %w", result.Error)
    }
    
    if result.RowsAffected == 0 {
        return ErrUserNotFound
    }
    
    return nil
}

// Complex queries
func (r *GormUserRepository) FindActiveUsersWithPosts(limit int) ([]*User, error) {
    var users []*User
    
    err := r.db.
        Joins("JOIN posts ON posts.author_id = users.id").
        Where("users.deleted_at IS NULL").
        Where("posts.published = ?", true).
        Group("users.id").
        Having("COUNT(posts.id) > ?", 0).
        Preload("Posts", "published = ?", true).
        Preload("Profile").
        Limit(limit).
        Find(&users).Error
    
    return users, err
}

// Scopes for reusable query logic
func ActiveUsers(db *gorm.DB) *gorm.DB {
    return db.Where("deleted_at IS NULL")
}

func WithRole(role string) func(db *gorm.DB) *gorm.DB {
    return func(db *gorm.DB) *gorm.DB {
        return db.Joins("JOIN user_roles ON user_roles.user_id = users.id").
            Joins("JOIN roles ON roles.id = user_roles.role_id").
            Where("roles.name = ?", role)
    }
}

func (r *GormUserRepository) FindAdmins() ([]*User, error) {
    var users []*User
    err := r.db.Scopes(ActiveUsers, WithRole("admin")).Find(&users).Error
    return users, err
}

// Batch operations
func (r *GormUserRepository) CreateBatch(users []*User) error {
    return r.db.CreateInBatches(users, 100).Error
}
```

### 3.3 Asociaciones y Eager Loading

```go
// PostRepository demonstrating associations
type PostRepository struct {
    db *gorm.DB
}

// Create post with tags
func (r *PostRepository) CreateWithTags(post *Post, tagNames []string) error {
    return r.db.Transaction(func(tx *gorm.DB) error {
        // Find or create tags
        var tags []Tag
        for _, name := range tagNames {
            var tag Tag
            err := tx.FirstOrCreate(&tag, Tag{Name: name}).Error
            if err != nil {
                return fmt.Errorf("find or create tag: %w", err)
            }
            tags = append(tags, tag)
        }
        
        post.Tags = tags
        
        // Create post with associations
        if err := tx.Create(post).Error; err != nil {
            return fmt.Errorf("create post: %w", err)
        }
        
        return nil
    })
}

// Find with nested preloading
func (r *PostRepository) FindWithComments(id uint) (*Post, error) {
    var post Post
    err := r.db.
        Preload("Author.Profile").
        Preload("Tags").
        Preload("Comments", func(db *gorm.DB) *gorm.DB {
            return db.Order("created_at DESC").Limit(10)
        }).
        Preload("Comments.User").
        First(&post, id).Error
    
    return &post, err
}

// Custom preloading
func (r *PostRepository) FindPublishedPosts(authorID uint, limit int) ([]*Post, error) {
    var posts []*Post
    
    err := r.db.
        Where("author_id = ? AND published = ?", authorID, true).
        Preload("Tags", func(db *gorm.DB) *gorm.DB {
            return db.Select("id", "name")
        }).
        Preload("Comments", func(db *gorm.DB) *gorm.DB {
            return db.
                Select("id", "content", "user_id", "created_at").
                Where("deleted_at IS NULL").
                Order("created_at DESC").
                Limit(5)
        }).
        Order("published_at DESC").
        Limit(limit).
        Find(&posts).Error
    
    return posts, err
}

// Lazy loading
func (r *PostRepository) LoadComments(post *Post) error {
    return r.db.Model(post).Association("Comments").Find(&post.Comments)
}

// Association mode operations
func (r *PostRepository) AddTag(postID uint, tagID uint) error {
    return r.db.Model(&Post{BaseModel: BaseModel{ID: postID}}).
        Association("Tags").
        Append(&Tag{ID: tagID})
}

func (r *PostRepository) RemoveTag(postID uint, tagID uint) error {
    return r.db.Model(&Post{BaseModel: BaseModel{ID: postID}}).
        Association("Tags").
        Delete(&Tag{ID: tagID})
}

func (r *PostRepository) ReplaceAllTags(postID uint, tagIDs []uint) error {
    tags := make([]Tag, len(tagIDs))
    for i, id := range tagIDs {
        tags[i] = Tag{ID: id}
    }
    
    return r.db.Model(&Post{BaseModel: BaseModel{ID: postID}}).
        Association("Tags").
        Replace(tags)
}
```

## 4. Migraciones

### 4.1 Migraciones con GORM

```go
// AutoMigration with GORM
func RunAutoMigrations(db *gorm.DB) error {
    return db.AutoMigrate(
        &User{},
        &Profile{},
        &Post{},
        &Comment{},
        &Tag{},
        &Role{},
    )
}

// Custom migration with more control
func MigrateDatabase(db *gorm.DB) error {
    migrator := db.Migrator()
    
    // Check if table exists
    if !migrator.HasTable(&User{}) {
        if err := migrator.CreateTable(&User{}); err != nil {
            return fmt.Errorf("create users table: %w", err)
        }
    }
    
    // Add column if not exists
    if !migrator.HasColumn(&User{}, "username") {
        if err := migrator.AddColumn(&User{}, "username"); err != nil {
            return fmt.Errorf("add username column: %w", err)
        }
    }
    
    // Create indexes
    if !migrator.HasIndex(&User{}, "idx_users_email") {
        if err := migrator.CreateIndex(&User{}, "Email"); err != nil {
            return fmt.Errorf("create email index: %w", err)
        }
    }
    
    // Add foreign key
    if !migrator.HasConstraint(&Post{}, "Author") {
        if err := migrator.CreateConstraint(&Post{}, "Author"); err != nil {
            return fmt.Errorf("create author constraint: %w", err)
        }
    }
    
    return nil
}

// Migration versioning system
type Migration struct {
    ID        uint      `gorm:"primarykey"`
    Version   string    `gorm:"uniqueIndex;not null"`
    AppliedAt time.Time
}

type MigrationFunc func(*gorm.DB) error

type MigrationManager struct {
    db         *gorm.DB
    migrations map[string]MigrationFunc
}

func NewMigrationManager(db *gorm.DB) *MigrationManager {
    return &MigrationManager{
        db:         db,
        migrations: make(map[string]MigrationFunc),
    }
}

func (m *MigrationManager) Register(version string, fn MigrationFunc) {
    m.migrations[version] = fn
}

func (m *MigrationManager) Run() error {
    // Ensure migrations table exists
    if err := m.db.AutoMigrate(&Migration{}); err != nil {
        return fmt.Errorf("create migrations table: %w", err)
    }
    
    // Get applied migrations
    var applied []Migration
    if err := m.db.Find(&applied).Error; err != nil {
        return fmt.Errorf("get applied migrations: %w", err)
    }
    
    appliedMap := make(map[string]bool)
    for _, mig := range applied {
        appliedMap[mig.Version] = true
    }
    
    // Run pending migrations
    versions := m.getSortedVersions()
    for _, version := range versions {
        if appliedMap[version] {
            continue
        }
        
        log.Printf("Running migration %s", version)
        
        if err := m.db.Transaction(func(tx *gorm.DB) error {
            // Run migration
            if err := m.migrations[version](tx); err != nil {
                return err
            }
            
            // Record migration
            return tx.Create(&Migration{
                Version:   version,
                AppliedAt: time.Now(),
            }).Error
        }); err != nil {
            return fmt.Errorf("run migration %s: %w", version, err)
        }
        
        log.Printf("Migration %s completed", version)
    }
    
    return nil
}

func (m *MigrationManager) getSortedVersions() []string {
    versions := make([]string, 0, len(m.migrations))
    for v := range m.migrations {
        versions = append(versions, v)
    }
    sort.Strings(versions)
    return versions
}

// Example migrations
func setupMigrations(mm *MigrationManager) {
    mm.Register("001_create_users", func(db *gorm.DB) error {
        type User struct {
            ID        uint      `gorm:"primarykey"`
            Email     string    `gorm:"uniqueIndex;not null"`
            CreatedAt time.Time
        }
        return db.Migrator().CreateTable(&User{})
    })
    
    mm.Register("002_add_username", func(db *gorm.DB) error {
        type User struct {
            Username string `gorm:"size:50"`
        }
        return db.Migrator().AddColumn(&User{}, "Username")
    })
    
    mm.Register("003_create_posts", func(db *gorm.DB) error {
        return db.Exec(`
            CREATE TABLE posts (
                id SERIAL PRIMARY KEY,
                title VARCHAR(200) NOT NULL,
                content TEXT,
                author_id INTEGER REFERENCES users(id),
                created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
            )
        `).Error
    })
}
```

### 4.2 Migraciones SQL con golang-migrate

```go
// Using golang-migrate/migrate
import (
    "github.com/golang-migrate/migrate/v4"
    "github.com/golang-migrate/migrate/v4/database/postgres"
    _ "github.com/golang-migrate/migrate/v4/source/file"
)

func RunMigrations(db *sql.DB, migrationsPath string) error {
    driver, err := postgres.WithInstance(db, &postgres.Config{})
    if err != nil {
        return fmt.Errorf("create migration driver: %w", err)
    }
    
    m, err := migrate.NewWithDatabaseInstance(
        "file://"+migrationsPath,
        "postgres",
        driver,
    )
    if err != nil {
        return fmt.Errorf("create migrate instance: %w", err)
    }
    
    // Run migrations
    if err := m.Up(); err != nil && err != migrate.ErrNoChange {
        return fmt.Errorf("run migrations: %w", err)
    }
    
    return nil
}

// Migration files structure:
// migrations/
//   001_create_users.up.sql
//   001_create_users.down.sql
//   002_add_posts.up.sql
//   002_add_posts.down.sql

// Example: 001_create_users.up.sql
/*
CREATE TABLE IF NOT EXISTS users (
    id BIGSERIAL PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    username VARCHAR(100) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_created_at ON users(created_at);
*/

// Example: 001_create_users.down.sql
/*
DROP TABLE IF EXISTS users;
*/
```

## 5. Optimización y Mejores Prácticas

### 5.1 Query Optimization

```go
// Query builder for complex queries
type QueryBuilder struct {
    db         *gorm.DB
    conditions []string
    args       []interface{}
    joins      []string
    preloads   []string
    order      string
    limit      int
    offset     int
}

func NewQueryBuilder(db *gorm.DB) *QueryBuilder {
    return &QueryBuilder{db: db}
}

func (qb *QueryBuilder) Where(condition string, args ...interface{}) *QueryBuilder {
    qb.conditions = append(qb.conditions, condition)
    qb.args = append(qb.args, args...)
    return qb
}

func (qb *QueryBuilder) Join(join string) *QueryBuilder {
    qb.joins = append(qb.joins, join)
    return qb
}

func (qb *QueryBuilder) Preload(association string) *QueryBuilder {
    qb.preloads = append(qb.preloads, association)
    return qb
}

func (qb *QueryBuilder) OrderBy(order string) *QueryBuilder {
    qb.order = order
    return qb
}

func (qb *QueryBuilder) Paginate(page, pageSize int) *QueryBuilder {
    qb.limit = pageSize
    qb.offset = (page - 1) * pageSize
    return qb
}

func (qb *QueryBuilder) Build() *gorm.DB {
    query := qb.db
    
    // Apply joins
    for _, join := range qb.joins {
        query = query.Joins(join)
    }
    
    // Apply conditions
    for i, condition := range qb.conditions {
        if i == 0 {
            query = query.Where(condition, qb.args...)
        } else {
            query = query.Where(condition)
        }
    }
    
    // Apply preloads
    for _, preload := range qb.preloads {
        query = query.Preload(preload)
    }
    
    // Apply order
    if qb.order != "" {
        query = query.Order(qb.order)
    }
    
    // Apply pagination
    if qb.limit > 0 {
        query = query.Limit(qb.limit)
    }
    if qb.offset > 0 {
        query = query.Offset(qb.offset)
    }
    
    return query
}

// Example usage
func (r *PostRepository) SearchPosts(filters PostFilters) ([]*Post, int64, error) {
    qb := NewQueryBuilder(r.db.Model(&Post{}))
    
    if filters.Title != "" {
        qb.Where("title ILIKE ?", "%"+filters.Title+"%")
    }
    
    if filters.AuthorID > 0 {
        qb.Where("author_id = ?", filters.AuthorID)
    }
    
    if filters.Published != nil {
        qb.Where("published = ?", *filters.Published)
    }
    
    if len(filters.Tags) > 0 {
        qb.Join("JOIN post_tags ON post_tags.post_id = posts.id").
            Join("JOIN tags ON tags.id = post_tags.tag_id").
            Where("tags.name IN ?", filters.Tags)
    }
    
    // Count total
    var total int64
    countQuery := qb.Build()
    if err := countQuery.Count(&total).Error; err != nil {
        return nil, 0, err
    }
    
    // Get results
    var posts []*Post
    resultsQuery := qb.
        Preload("Author").
        Preload("Tags").
        OrderBy("created_at DESC").
        Paginate(filters.Page, filters.PageSize).
        Build()
    
    if err := resultsQuery.Find(&posts).Error; err != nil {
        return nil, 0, err
    }
    
    return posts, total, nil
}

// Index hints
func (r *UserRepository) FindByEmailOptimized(email string) (*User, error) {
    var user User
    err := r.db.
        Table("users USE INDEX (idx_users_email)").
        Where("email = ?", email).
        First(&user).Error
    
    return &user, err
}

// Raw SQL for complex queries
func (r *StatsRepository) GetUserStatistics(userID uint) (*UserStats, error) {
    var stats UserStats
    
    err := r.db.Raw(`
        SELECT 
            u.id as user_id,
            COUNT(DISTINCT p.id) as post_count,
            COUNT(DISTINCT c.id) as comment_count,
            COALESCE(SUM(p.view_count), 0) as total_views,
            COALESCE(AVG(p.view_count), 0) as avg_views_per_post,
            MAX(p.created_at) as last_post_date
        FROM users u
        LEFT JOIN posts p ON p.author_id = u.id AND p.deleted_at IS NULL
        LEFT JOIN comments c ON c.user_id = u.id AND c.deleted_at IS NULL
        WHERE u.id = ?
        GROUP BY u.id
    `, userID).Scan(&stats).Error
    
    return &stats, err
}
```

### 5.2 Connection Pooling y Performance

```go
// Database manager with health checks
type DatabaseManager struct {
    db          *gorm.DB
    sqlDB       *sql.DB
    healthCheck time.Duration
    done        chan bool
}

func NewDatabaseManager(dsn string) (*DatabaseManager, error) {
    db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
        PrepareStmt:              true,
        DisableForeignKeyConstraintWhenMigrating: true,
    })
    
    if err != nil {
        return nil, err
    }
    
    sqlDB, err := db.DB()
    if err != nil {
        return nil, err
    }
    
    dm := &DatabaseManager{
        db:          db,
        sqlDB:       sqlDB,
        healthCheck: 30 * time.Second,
        done:        make(chan bool),
    }
    
    // Configure connection pool
    dm.configurePool()
    
    // Start health check
    go dm.startHealthCheck()
    
    return dm, nil
}

func (dm *DatabaseManager) configurePool() {
    // Set maximum number of open connections
    dm.sqlDB.SetMaxOpenConns(25)
    
    // Set maximum number of idle connections
    dm.sqlDB.SetMaxIdleConns(5)
    
    // Set maximum lifetime of a connection
    dm.sqlDB.SetConnMaxLifetime(5 * time.Minute)
    
    // Set maximum idle time
    dm.sqlDB.SetConnMaxIdleTime(10 * time.Minute)
}

func (dm *DatabaseManager) startHealthCheck() {
    ticker := time.NewTicker(dm.healthCheck)
    defer ticker.Stop()
    
    for {
        select {
        case <-ticker.C:
            ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
            if err := dm.sqlDB.PingContext(ctx); err != nil {
                log.Printf("Database health check failed: %v", err)
                // Could trigger alerts here
            }
            cancel()
            
        case <-dm.done:
            return
        }
    }
}

func (dm *DatabaseManager) GetDB() *gorm.DB {
    return dm.db
}

func (dm *DatabaseManager) Close() error {
    close(dm.done)
    return dm.sqlDB.Close()
}

func (dm *DatabaseManager) Stats() sql.DBStats {
    return dm.sqlDB.Stats()
}

// Monitoring middleware
func DatabaseMetricsMiddleware(dm *DatabaseManager) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            stats := dm.Stats()
            
            // Log or send to monitoring system
            log.Printf("DB Stats - Open: %d, Idle: %d, InUse: %d, WaitCount: %d",
                stats.OpenConnections,
                stats.Idle,
                stats.InUse,
                stats.WaitCount,
            )
            
            next.ServeHTTP(w, r)
        })
    }
}
```

### 5.3 Caching Strategy

```go
// Cache layer for database
type CachedRepository struct {
    db    *gorm.DB
    cache cache.Cache
    ttl   time.Duration
}

func NewCachedRepository(db *gorm.DB, cache cache.Cache) *CachedRepository {
    return &CachedRepository{
        db:    db,
        cache: cache,
        ttl:   5 * time.Minute,
    }
}

func (r *CachedRepository) GetUser(ctx context.Context, id uint) (*User, error) {
    key := fmt.Sprintf("user:%d", id)
    
    // Try cache first
    if cached, found := r.cache.Get(key); found {
        return cached.(*User), nil
    }
    
    // Query database
    var user User
    if err := r.db.First(&user, id).Error; err != nil {
        return nil, err
    }
    
    // Store in cache
    r.cache.Set(key, &user, r.ttl)
    
    return &user, nil
}

func (r *CachedRepository) InvalidateUser(id uint) {
    key := fmt.Sprintf("user:%d", id)
    r.cache.Delete(key)
}

// Query result caching
func (r *CachedRepository) GetPopularPosts(ctx context.Context, limit int) ([]*Post, error) {
    key := fmt.Sprintf("popular_posts:%d", limit)
    
    // Try cache
    if cached, found := r.cache.Get(key); found {
        return cached.([]*Post), nil
    }
    
    // Complex query
    var posts []*Post
    err := r.db.
        Joins("LEFT JOIN post_views ON post_views.post_id = posts.id").
        Where("posts.published = ? AND posts.published_at > ?", true, time.Now().AddDate(0, -1, 0)).
        Group("posts.id").
        Order("COUNT(post_views.id) DESC").
        Limit(limit).
        Preload("Author").
        Preload("Tags").
        Find(&posts).Error
    
    if err != nil {
        return nil, err
    }
    
    // Cache for shorter duration for popular content
    r.cache.Set(key, posts, 1*time.Minute)
    
    return posts, nil
}

// Cache-aside pattern with loader function
func (r *CachedRepository) GetOrLoad(key string, loader func() (interface{}, error)) (interface{}, error) {
    // Check cache
    if value, found := r.cache.Get(key); found {
        return value, nil
    }
    
    // Load from source
    value, err := loader()
    if err != nil {
        return nil, err
    }
    
    // Store in cache
    r.cache.Set(key, value, r.ttl)
    
    return value, nil
}
```

## 6. Patrones de Diseño para Acceso a Datos

### 6.1 Repository Pattern

```go
// Generic repository interface
type Repository[T any] interface {
    Create(ctx context.Context, entity *T) error
    GetByID(ctx context.Context, id uint) (*T, error)
    Update(ctx context.Context, entity *T) error
    Delete(ctx context.Context, id uint) error
    List(ctx context.Context, opts ListOptions) ([]*T, int64, error)
}

// Base repository implementation
type BaseRepository[T any] struct {
    db *gorm.DB
}

func NewBaseRepository[T any](db *gorm.DB) *BaseRepository[T] {
    return &BaseRepository[T]{db: db}
}

func (r *BaseRepository[T]) Create(ctx context.Context, entity *T) error {
    return r.db.WithContext(ctx).Create(entity).Error
}

func (r *BaseRepository[T]) GetByID(ctx context.Context, id uint) (*T, error) {
    var entity T
    err := r.db.WithContext(ctx).First(&entity, id).Error
    if err == gorm.ErrRecordNotFound {
        return nil, ErrNotFound
    }
    return &entity, err
}

func (r *BaseRepository[T]) Update(ctx context.Context, entity *T) error {
    return r.db.WithContext(ctx).Save(entity).Error
}

func (r *BaseRepository[T]) Delete(ctx context.Context, id uint) error {
    result := r.db.WithContext(ctx).Delete(new(T), id)
    if result.Error != nil {
        return result.Error
    }
    if result.RowsAffected == 0 {
        return ErrNotFound
    }
    return nil
}

func (r *BaseRepository[T]) List(ctx context.Context, opts ListOptions) ([]*T, int64, error) {
    var entities []*T
    var total int64
    
    query := r.db.WithContext(ctx).Model(new(T))
    
    // Apply filters
    for field, value := range opts.Filters {
        query = query.Where(fmt.Sprintf("%s = ?", field), value)
    }
    
    // Count total
    if err := query.Count(&total).Error; err != nil {
        return nil, 0, err
    }
    
    // Apply sorting
    if opts.Sort != "" {
        order := "ASC"
        if opts.Order == "desc" {
            order = "DESC"
        }
        query = query.Order(fmt.Sprintf("%s %s", opts.Sort, order))
    }
    
    // Apply pagination
    if opts.Limit > 0 {
        query = query.Limit(opts.Limit)
    }
    if opts.Offset > 0 {
        query = query.Offset(opts.Offset)
    }
    
    // Execute query
    if err := query.Find(&entities).Error; err != nil {
        return nil, 0, err
    }
    
    return entities, total, nil
}

// Specialized repository extending base
type UserRepository interface {
    Repository[User]
    GetByEmail(ctx context.Context, email string) (*User, error)
    GetByUsername(ctx context.Context, username string) (*User, error)
    SearchUsers(ctx context.Context, query string, opts ListOptions) ([]*User, int64, error)
}

type userRepository struct {
    *BaseRepository[User]
}

func NewUserRepository(db *gorm.DB) UserRepository {
    return &userRepository{
        BaseRepository: NewBaseRepository[User](db),
    }
}

func (r *userRepository) GetByEmail(ctx context.Context, email string) (*User, error) {
    var user User
    err := r.db.WithContext(ctx).Where("email = ?", email).First(&user).Error
    if err == gorm.ErrRecordNotFound {
        return nil, ErrNotFound
    }
    return &user, err
}

func (r *userRepository) SearchUsers(ctx context.Context, query string, opts ListOptions) ([]*User, int64, error) {
    // Custom search implementation
    searchQuery := r.db.WithContext(ctx).Model(&User{}).
        Where("username ILIKE ? OR email ILIKE ?", "%"+query+"%", "%"+query+"%")
    
    var total int64
    if err := searchQuery.Count(&total).Error; err != nil {
        return nil, 0, err
    }
    
    var users []*User
    err := searchQuery.
        Limit(opts.Limit).
        Offset(opts.Offset).
        Find(&users).Error
    
    return users, total, err
}
```

### 6.2 Unit of Work Pattern

```go
// UnitOfWork manages transactions across repositories
type UnitOfWork interface {
    Users() UserRepository
    Posts() PostRepository
    Comments() CommentRepository
    Commit() error
    Rollback() error
}

type unitOfWork struct {
    db       *gorm.DB
    tx       *gorm.DB
    users    UserRepository
    posts    PostRepository
    comments CommentRepository
}

func NewUnitOfWork(db *gorm.DB) UnitOfWork {
    tx := db.Begin()
    return &unitOfWork{
        db:       db,
        tx:       tx,
        users:    NewUserRepository(tx),
        posts:    NewPostRepository(tx),
        comments: NewCommentRepository(tx),
    }
}

func (uow *unitOfWork) Users() UserRepository {
    return uow.users
}

func (uow *unitOfWork) Posts() PostRepository {
    return uow.posts
}

func (uow *unitOfWork) Comments() CommentRepository {
    return uow.comments
}

func (uow *unitOfWork) Commit() error {
    return uow.tx.Commit().Error
}

func (uow *unitOfWork) Rollback() error {
    return uow.tx.Rollback().Error
}

// Usage example
func (s *BlogService) CreatePostWithComments(ctx context.Context, postData CreatePostRequest) error {
    uow := NewUnitOfWork(s.db)
    defer func() {
        if r := recover(); r != nil {
            uow.Rollback()
            panic(r)
        }
    }()
    
    // Create post
    post := &Post{
        Title:    postData.Title,
        Content:  postData.Content,
        AuthorID: postData.AuthorID,
    }
    
    if err := uow.Posts().Create(ctx, post); err != nil {
        uow.Rollback()
        return err
    }
    
    // Create initial comment if provided
    if postData.InitialComment != "" {
        comment := &Comment{
            PostID:  post.ID,
            UserID:  postData.AuthorID,
            Content: postData.InitialComment,
        }
        
        if err := uow.Comments().Create(ctx, comment); err != nil {
            uow.Rollback()
            return err
        }
    }
    
    // Update user post count
    user, err := uow.Users().GetByID(ctx, postData.AuthorID)
    if err != nil {
        uow.Rollback()
        return err
    }
    
    user.PostCount++
    if err := uow.Users().Update(ctx, user); err != nil {
        uow.Rollback()
        return err
    }
    
    return uow.Commit()
}
```

## 7. Testing con Bases de Datos

### 7.1 Testing con Base de Datos Real

```go
// Test helpers
func SetupTestDB(t *testing.T) *gorm.DB {
    // Use test database
    dsn := "host=localhost user=test dbname=test_db sslmode=disable"
    db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
    require.NoError(t, err)
    
    // Run migrations
    err = db.AutoMigrate(&User{}, &Post{}, &Comment{})
    require.NoError(t, err)
    
    // Clean data before tests
    cleanTestData(db)
    
    return db
}

func cleanTestData(db *gorm.DB) {
    db.Exec("TRUNCATE TABLE users, posts, comments RESTART IDENTITY CASCADE")
}

func TestUserRepository(t *testing.T) {
    db := SetupTestDB(t)
    defer cleanTestData(db)
    
    repo := NewUserRepository(db)
    
    t.Run("Create", func(t *testing.T) {
        user := &User{
            Username: "testuser",
            Email:    "test@example.com",
            Password: "hashed",
        }
        
        err := repo.Create(context.Background(), user)
        assert.NoError(t, err)
        assert.NotZero(t, user.ID)
    })
    
    t.Run("GetByEmail", func(t *testing.T) {
        user, err := repo.GetByEmail(context.Background(), "test@example.com")
        assert.NoError(t, err)
        assert.Equal(t, "testuser", user.Username)
    })
}
```

### 7.2 Testing con SQLite en Memoria

```go
func SetupInMemoryDB() *gorm.DB {
    db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
    if err != nil {
        panic(err)
    }
    
    // Run migrations
    db.AutoMigrate(&User{}, &Post{}, &Comment{})
    
    return db
}

func TestPostRepository(t *testing.T) {
    db := SetupInMemoryDB()
    repo := NewPostRepository(db)
    
    // Seed test data
    author := &User{Username: "author", Email: "author@test.com"}
    db.Create(author)
    
    t.Run("CreateWithTags", func(t *testing.T) {
        post := &Post{
            Title:    "Test Post",
            Content:  "Content",
            AuthorID: author.ID,
        }
        
        err := repo.CreateWithTags(post, []string{"go", "testing"})
        assert.NoError(t, err)
        
        // Verify tags were created
        var tags []Tag
        db.Find(&tags)
        assert.Len(t, tags, 2)
    })
}
```

### 7.3 Mocking Database

```go
// Database interface for mocking
type Database interface {
    Create(value interface{}) error
    First(dest interface{}, conds ...interface{}) error
    Save(value interface{}) error
    Delete(value interface{}, conds ...interface{}) error
    Find(dest interface{}, conds ...interface{}) error
}

// Mock implementation
type MockDB struct {
    mock.Mock
}

func (m *MockDB) Create(value interface{}) error {
    args := m.Called(value)
    return args.Error(0)
}

func (m *MockDB) First(dest interface{}, conds ...interface{}) error {
    args := m.Called(dest, conds)
    return args.Error(0)
}

// Service with injected database
type UserService struct {
    db Database
}

func (s *UserService) CreateUser(user *User) error {
    // Business logic
    user.CreatedAt = time.Now()
    return s.db.Create(user)
}

// Test with mock
func TestUserService(t *testing.T) {
    mockDB := new(MockDB)
    service := &UserService{db: mockDB}
    
    user := &User{Username: "test", Email: "test@example.com"}
    
    mockDB.On("Create", user).Return(nil)
    
    err := service.CreateUser(user)
    assert.NoError(t, err)
    mockDB.AssertExpectations(t)
}
```

## Conclusión

En este módulo hemos cubierto:

1. **database/sql**: Uso directo para control total sobre las consultas
2. **GORM**: ORM potente con características avanzadas
3. **Migraciones**: Gestión de esquema de base de datos
4. **Transacciones**: Manejo de operaciones atómicas
5. **Optimización**: Técnicas para mejorar el rendimiento
6. **Patrones**: Repository y Unit of Work para código mantenible
7. **Testing**: Estrategias para probar código de base de datos

La elección entre SQL directo y ORM depende de las necesidades del proyecto. SQL directo ofrece máximo control y rendimiento, mientras que GORM proporciona productividad y características avanzadas.

## Recursos Adicionales

- [database/sql Tutorial](http://go-database-sql.org/)
- [GORM Documentation](https://gorm.io/)
- [golang-migrate](https://github.com/golang-migrate/migrate)
- [SQL Performance Explained](https://sql-performance-explained.com/)
- [PostgreSQL Documentation](https://www.postgresql.org/docs/)