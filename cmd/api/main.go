package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/hoerilahyar/lms-api/internal/config"
	"github.com/hoerilahyar/lms-api/internal/database"
	"github.com/hoerilahyar/lms-api/internal/router"
	"github.com/hoerilahyar/lms-api/pkg/logger"
)

func main() {
	if err := run(); err != nil {
		if logger.Log != nil {
			logger.Log.Error("Application terminated",
				"error", err,
			)
		} else {
			fmt.Fprintf(os.Stderr, "Application failed: %v\n", err)
		}

		os.Exit(1)
	}
}

func run() error {
	// Load application configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		return fmt.Errorf("failed to load configuration: %w", err)
	}

	// Initialize logger
	if err := logger.InitLogger(cfg.App.Env); err != nil {
		return fmt.Errorf("failed to initialize logger: %w", err)
	}

	defer func() {
		if err := logger.CloseLogger(); err != nil {
			logger.Log.Error("Failed to close logger", "error", err)
		}
	}()

	logger.Log.Info("Application initializing",
		"app", cfg.App.Name,
		"env", cfg.App.Env,
		"version", cfg.App.Version,
	)

	// Configure Gin
	if cfg.App.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}

	// Connect PostgreSQL
	db, err := database.ConnectPostgres(cfg.Database)
	if err != nil {
		return fmt.Errorf("failed to connect database: %w", err)
	}

	defer func() {
		if err := database.ClosePostgres(db); err != nil {
			logger.Log.Error("Failed to close database", "error", err)
		}
	}()

	logger.Log.Info("Database connected successfully")

	// Setup router
	r := router.SetupRouter(db, cfg)

	// HTTP server configuration
	serverAddr := cfg.Server.Host + ":" + cfg.Server.Port

	srv := &http.Server{
		Addr:         serverAddr,
		Handler:      r,
		ReadTimeout:  time.Duration(cfg.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(cfg.Server.WriteTimeout) * time.Second,
	}

	// Start server
	serverErr := make(chan error, 1)

	go func() {
		logger.Log.Info("HTTP server starting",
			"app", cfg.App.Name,
			"addr", serverAddr,
		)

		serverErr <- srv.ListenAndServe()
	}()

	// Wait for shutdown signal or server error
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(stop)

	select {
	case err := <-serverErr:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("HTTP server failed: %w", err)
		}

	case sig := <-stop:
		logger.Log.Info("Shutdown signal received",
			"signal", sig.String(),
		)
	}

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(
		context.Background(),
		15*time.Second,
	)
	defer cancel()

	logger.Log.Info("Shutting down HTTP server")

	if err := srv.Shutdown(ctx); err != nil {
		logger.Log.Error("Graceful shutdown failed", "error", err)

		if closeErr := srv.Close(); closeErr != nil {
			return fmt.Errorf("failed to force close HTTP server: %w", closeErr)
		}
	}

	logger.Log.Info("Application stopped successfully")

	return nil
}
