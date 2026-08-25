package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"file_sharing_platform/internal/config"
	"file_sharing_platform/internal/database"
	"file_sharing_platform/internal/handler"
	"file_sharing_platform/internal/repository"
	"file_sharing_platform/internal/router"
	"file_sharing_platform/internal/service"
	"file_sharing_platform/internal/worker"
)

func main() {
	// Initialize logger
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	// Load config
	cfg := config.LoadConfig()

	// Initialize database
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	db, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("Failed to connect to database", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer db.Close()
	logger.Info("Connected to database")

	// Initialize dependencies
	userRepo := repository.NewUserRepository(db)
	fileRepo := repository.NewFileRepository(db)
	
	jobRepo := repository.NewJobRepository(db)

	authService := service.NewAuthService(userRepo, cfg)
	fileService := service.NewFileService(fileRepo, userRepo, jobRepo)
	
	authHandler := handler.NewAuthHandler(authService)
	fileHandler := handler.NewFileHandler(fileService)
	systemHandler := handler.NewSystemHandler(fileRepo)

	// Background worker
	bgWorker := worker.NewWorker(jobRepo, fileRepo, logger)
	bgCtx, bgCancel := context.WithCancel(context.Background())
	defer bgCancel()
	go bgWorker.Start(bgCtx)

	// Initialize router
	r := router.NewRouter(cfg, logger, authHandler, fileHandler, systemHandler)

	// Start server with graceful shutdown
	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: r,
	}

	go func() {
		logger.Info(fmt.Sprintf("Starting server on port %s", cfg.Port))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("Server failed to start", slog.String("error", err.Error()))
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("Shutting down server...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("Server forced to shutdown", slog.String("error", err.Error()))
	}

	logger.Info("Server exiting")
}
