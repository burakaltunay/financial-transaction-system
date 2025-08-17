package main

import (
	"context"
	"financial-system/internal/config"
	"financial-system/internal/database"
	"financial-system/internal/handlers"
	"financial-system/internal/middleware"
	"financial-system/internal/repository"
	"financial-system/internal/services"
	"financial-system/pkg/logger"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/mux"
	"github.com/rs/zerolog/log"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to load configuration")
	}

	// Initialize logger
	logger := logger.New(cfg.LogLevel, cfg.LogFormat)
	logger.Info().Msg("Starting Financial System")

	// Initialize database
	db, err := database.New(cfg.Database)
	if err != nil {
		logger.Fatal().Err(err).Msg("Failed to connect to database")
	}
	defer db.Close()

	// Run migrations
	if err := database.RunMigrations(cfg.MigrationPath, cfg.Database); err != nil {
		logger.Fatal().Err(err).Msg("Failed to run database migrations")
	}

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	balanceRepo := repository.NewBalanceRepository(db)
	transactionRepo := repository.NewTransactionRepository(db)

	// Initialize services
	authService := services.NewAuthService(userRepo, cfg.JWT)
	userService := services.NewUserService(userRepo)
	balanceService := services.NewBalanceService(balanceRepo, transactionRepo)
	transactionService := services.NewTransactionService(transactionRepo, balanceRepo)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authService)
	userHandler := handlers.NewUserHandler(userService)
	balanceHandler := handlers.NewBalanceHandler(balanceService)
	transactionHandler := handlers.NewTransactionHandler(transactionService)

	// Initialize router
	router := mux.NewRouter()

	// Health check endpoint
	router.HandleFunc("/healthz", handlers.HealthCheck(db)).Methods("GET")
	router.HandleFunc("/metrics", handlers.Metrics()).Methods("GET")

	// API routes
	api := router.PathPrefix("/api/v1").Subrouter()

	// Auth routes (no middleware)
	api.HandleFunc("/auth/register", authHandler.Register).Methods("POST")
	api.HandleFunc("/auth/login", authHandler.Login).Methods("POST")
	api.HandleFunc("/auth/refresh", authHandler.Refresh).Methods("POST")

	// Protected routes
	protected := api.PathPrefix("").Subrouter()
	protected.Use(middleware.Auth(authService))
	protected.Use(middleware.RequestID())
	protected.Use(middleware.RequestLogger(logger))
	protected.Use(middleware.RateLimit(cfg.RateLimit))

	// User routes
	protected.HandleFunc("/users/me", userHandler.GetProfile).Methods("GET")

	// Balance routes
	protected.HandleFunc("/balances/current", balanceHandler.GetCurrentBalance).Methods("GET")

	// Transaction routes
	protected.HandleFunc("/transactions/credit", transactionHandler.Credit).Methods("POST")
	protected.HandleFunc("/transactions/debit", transactionHandler.Debit).Methods("POST")
	protected.HandleFunc("/transactions/transfer", transactionHandler.Transfer).Methods("POST")
	protected.HandleFunc("/transactions/history", transactionHandler.GetHistory).Methods("GET")
	protected.HandleFunc("/transactions/{id}", transactionHandler.GetByID).Methods("GET")

	// Apply global middleware
	router.Use(middleware.CORS(cfg.CORS))
	router.Use(middleware.ErrorHandler())

	// Create HTTP server
	server := &http.Server{
		Addr:         fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in goroutine
	go func() {
		logger.Info().Str("address", server.Addr).Msg("Starting HTTP server")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal().Err(err).Msg("Failed to start server")
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info().Msg("Shutting down server...")

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logger.Error().Err(err).Msg("Server forced to shutdown")
	}

	logger.Info().Msg("Server exited")
} 