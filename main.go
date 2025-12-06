package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/justinndidit/go-ai-doc/internal/api"
	"github.com/justinndidit/go-ai-doc/internal/config"
	"github.com/justinndidit/go-ai-doc/internal/database"
	"github.com/justinndidit/go-ai-doc/internal/repository"
	"github.com/justinndidit/go-ai-doc/internal/services/llm"
	"github.com/justinndidit/go-ai-doc/internal/services/minio"
	"github.com/justinndidit/go-ai-doc/internal/util"
)

const DefaultContextTimeout = 30

func main() {
	logger := util.NewLogger()
	logger.Info().Msg("Application starting...")

	cfg, err := config.LoadConfig()
	if err != nil {
		logger.Fatal().Err(err).Msg("failed to load config")
	}
	logger.Info().Msg("Config loaded successfully")

	// Migration with timeout
	migrateCtx, cancelMigrate := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancelMigrate()

	logger.Info().Msg("Starting database migration...")

	if err = database.Migrate(migrateCtx, logger, cfg); err != nil {
		logger.Fatal().Err(err).Msg("failed to migrate database")
	}
	logger.Info().Msg("Database migration completed")
	logger.Info().Msg("Connecting to database...")

	db, err := database.New(cfg, logger)
	if err != nil {
		logger.Fatal().Err(err).Msg("failed to initialize database")
	}
	logger.Info().Msg("Database connected successfully")

	repo := repository.New(logger, db.Pool)
	minioClient := minio.NewMinioClient(cfg.Minio)
	llmClient := llm.New(&cfg.LLM, logger)
	handler := api.NewHandler(repo, minioClient, llmClient)

	router := api.SetupRoutes(handler)

	server := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      router,
		ReadTimeout:  time.Duration(cfg.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(cfg.Server.WriteTimeout) * time.Second,
		IdleTimeout:  time.Duration(cfg.Server.IdleTimeout) * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	go func() {
		logger.Info().Msg(fmt.Sprintf("Starting HTTP server on port %s", cfg.Server.Port))
		if err = server.ListenAndServe(); err != nil {
			logger.Fatal().Err(err).Msg("failed to start server")
		}
	}()
	logger.Info().Msg("Server is ready to accept connections")

	// Wait for interrupt signal
	<-ctx.Done()

	logger.Info().Msg("Shutdown signal received, starting graceful shutdown...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), DefaultContextTimeout*time.Second)
	defer cancel()

	if err = server.Shutdown(shutdownCtx); err != nil {
		logger.Fatal().Err(err).Msg("server forced to shutdown")
	}

	logger.Info().Msg("server exited properly")
}
