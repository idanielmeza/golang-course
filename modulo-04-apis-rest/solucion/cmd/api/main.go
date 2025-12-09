package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"go.uber.org/zap"
	
	"task-api/internal/config"
	"task-api/internal/handler"
	customMiddleware "task-api/internal/middleware"
	"task-api/internal/repository"
	"task-api/internal/service"
	"task-api/internal/validator"
	"task-api/pkg/auth"
	"task-api/pkg/response"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Failed to load configuration:", err)
	}
	
	// Setup logger
	logger, err := setupLogger(cfg.Log)
	if err != nil {
		log.Fatal("Failed to setup logger:", err)
	}
	defer logger.Sync()
	
	// Initialize dependencies
	validator := validator.New()
	jwtManager := auth.NewJWTManager(cfg.JWT.Secret, cfg.JWT.AccessExpiry, cfg.JWT.RefreshExpiry)
	
	// Initialize repositories (in-memory for this example)
	userRepo := repository.NewInMemoryUserRepository()
	taskRepo := repository.NewInMemoryTaskRepository()
	commentRepo := repository.NewInMemoryCommentRepository()
	
	// Initialize services
	authService := service.NewAuthService(userRepo, jwtManager)
	userService := service.NewUserService(userRepo)
	taskService := service.NewTaskService(taskRepo, userRepo)
	statsService := service.NewStatsService(taskRepo)
	
	// Initialize handlers
	authHandler := handler.NewAuthHandler(authService, validator)
	userHandler := handler.NewUserHandler(userService, validator)
	taskHandler := handler.NewTaskHandler(taskService, validator)
	commentHandler := handler.NewCommentHandler(commentRepo, taskRepo, validator)
	statsHandler := handler.NewStatsHandler(statsService)
	
	// Setup router
	router := setupRouter(cfg, logger, jwtManager, 
		authHandler, userHandler, taskHandler, commentHandler, statsHandler)
	
	// Create server
	srv := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
	
	// Start server
	go func() {
		logger.Info("Starting server", zap.String("port", cfg.Server.Port))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Server failed to start", zap.Error(err))
		}
	}()
	
	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	
	// Graceful shutdown
	logger.Info("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	
	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("Server forced to shutdown", zap.Error(err))
	}
	
	logger.Info("Server exited")
}

func setupRouter(
	cfg *config.Config,
	logger *zap.Logger,
	jwtManager *auth.JWTManager,
	authHandler *handler.AuthHandler,
	userHandler *handler.UserHandler,
	taskHandler *handler.TaskHandler,
	commentHandler *handler.CommentHandler,
	statsHandler *handler.StatsHandler,
) chi.Router {
	r := chi.NewRouter()
	
	// Global middleware
	r.Use(middleware.RequestID)
	r.Use(customMiddleware.RequestID)
	r.Use(customMiddleware.Logger(logger))
	r.Use(customMiddleware.Recover(logger))
	r.Use(customMiddleware.CORS(customMiddleware.CORSConfig{
		AllowedOrigins: cfg.CORS.AllowedOrigins,
		AllowedMethods: cfg.CORS.AllowedMethods,
		AllowedHeaders: cfg.CORS.AllowedHeaders,
		MaxAge:         86400, // 24 hours
	}))
	
	// Rate limiting
	rateLimiter := customMiddleware.NewIPRateLimiter(cfg.RateLimit.Requests, cfg.RateLimit.Requests)
	r.Use(customMiddleware.RateLimit(rateLimiter))
	
	// Health check
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		response.JSON(w, http.StatusOK, map[string]string{
			"status": "healthy",
			"time":   time.Now().Format(time.RFC3339),
		})
	})
	
	// API routes
	r.Route("/api/v1", func(r chi.Router) {
		// Auth routes (public)
		r.Route("/auth", func(r chi.Router) {
			r.Post("/register", authHandler.Register)
			r.Post("/login", authHandler.Login)
			r.Post("/refresh", authHandler.Refresh)
			r.Post("/logout", authHandler.Logout)
		})
		
		// Protected routes
		r.Group(func(r chi.Router) {
			r.Use(customMiddleware.Auth(jwtManager))
			
			// User routes
			r.Route("/users", func(r chi.Router) {
				r.With(customMiddleware.RequireRole("admin")).Get("/", userHandler.List)
				r.Get("/me", userHandler.GetProfile)
				r.Get("/{id}", userHandler.GetByID)
				r.Put("/{id}", userHandler.Update)
				r.With(customMiddleware.RequireRole("admin")).Delete("/{id}", userHandler.Delete)
			})
			
			// Task routes
			r.Route("/tasks", func(r chi.Router) {
				r.Get("/", taskHandler.List)
				r.Post("/", taskHandler.Create)
				r.Get("/{id}", taskHandler.GetByID)
				r.Put("/{id}", taskHandler.Update)
				r.Delete("/{id}", taskHandler.Delete)
				r.Patch("/{id}/status", taskHandler.UpdateStatus)
				r.Post("/{id}/assign", taskHandler.AssignTask)
				
				// Comments sub-routes
				r.Get("/{id}/comments", commentHandler.ListByTask)
				r.Post("/{id}/comments", commentHandler.Create)
			})
			
			// Comment routes
			r.Route("/comments", func(r chi.Router) {
				r.Delete("/{id}", commentHandler.Delete)
			})
			
			// Stats routes
			r.Route("/stats", func(r chi.Router) {
				r.Get("/overview", statsHandler.GetOverview)
				r.Get("/user/{userId}", statsHandler.GetUserStats)
			})
		})
	})
	
	// 404 handler
	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		response.Error(w, http.StatusNotFound, "ROUTE_NOT_FOUND", 
			fmt.Sprintf("Route %s %s not found", r.Method, r.URL.Path))
	})
	
	// 405 handler
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		response.Error(w, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", 
			fmt.Sprintf("Method %s not allowed for %s", r.Method, r.URL.Path))
	})
	
	return r
}

func setupLogger(cfg config.LogConfig) (*zap.Logger, error) {
	var zapCfg zap.Config
	
	if cfg.Format == "json" {
		zapCfg = zap.NewProductionConfig()
	} else {
		zapCfg = zap.NewDevelopmentConfig()
	}
	
	// Set log level
	switch cfg.Level {
	case "debug":
		zapCfg.Level.SetLevel(zap.DebugLevel)
	case "info":
		zapCfg.Level.SetLevel(zap.InfoLevel)
	case "warn":
		zapCfg.Level.SetLevel(zap.WarnLevel)
	case "error":
		zapCfg.Level.SetLevel(zap.ErrorLevel)
	default:
		zapCfg.Level.SetLevel(zap.InfoLevel)
	}
	
	return zapCfg.Build()
}