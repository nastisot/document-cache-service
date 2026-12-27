package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/nastisot/document-cache-service/internal/application/auth"
	"github.com/nastisot/document-cache-service/internal/application/document"
	"github.com/nastisot/document-cache-service/internal/config"
	"github.com/nastisot/document-cache-service/internal/domain"
	"github.com/nastisot/document-cache-service/internal/infrastructure/cache"
	"github.com/nastisot/document-cache-service/internal/infrastructure/postgres"
	"github.com/nastisot/document-cache-service/internal/infrastructure/security"
	"github.com/nastisot/document-cache-service/internal/infrastructure/storage"
	httptransport "github.com/nastisot/document-cache-service/internal/transport/http"
)

type systemClock struct{}

func (systemClock) Now() time.Time {
	return time.Now().UTC()
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout,
		&slog.HandlerOptions{
			Level: slog.LevelInfo,
		},
	))

	if err := run(logger); err != nil {
		logger.Error("application terminated", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := postgres.NewPool(ctx, cfg.Database)
	if err != nil {
		return fmt.Errorf("initialize database: %w", err)
	}
	defer pool.Close()

	logger.Info("database connection established")

	userRepository := postgres.NewUserRepository(pool)
	sessionRepository := postgres.NewSessionRepository(pool)

	passwordHasher := security.NewArgon2Hasher()
	tokenProvider := security.NewTokenProvider()

	authService := auth.NewService(userRepository, sessionRepository, passwordHasher, tokenProvider, systemClock{}, cfg.Auth.AdminToken, cfg.Auth.SessionTTL)
	authHandler := httptransport.NewAuthHandler(authService, logger)

	fileStorage, err := storage.NewLocalStorage(cfg.Storage.Path)
	if err != nil {
		return fmt.Errorf("initialize file storage: %w", err)
	}

	documentRepository := postgres.NewDocumentRepository(pool)
	documentService := document.NewService(documentRepository, userRepository, fileStorage, cfg.Storage.MaxFileSize, cfg.Storage.MaxJSONSize)
	documentService.SetLogger(logger)
	documentHandler := httptransport.NewDocumentHandler(documentService, authService, logger, cfg.Storage.MaxFileSize, cfg.Storage.MaxJSONSize)

	listCache, err := cache.NewLRU[document.ListCacheKey, []document.DocumentSummary](
		cfg.Cache.ListCapacity,
		cfg.Cache.TTL,
	)
	if err != nil {
		return fmt.Errorf("create list cache: %w", err)
	}

	metadataCache, err := cache.NewLRU[string, domain.Document](
		cfg.Cache.MetadataCapacity,
		cfg.Cache.TTL,
	)
	if err != nil {
		return fmt.Errorf("create metadata cache: %w", err)
	}

	contentCache, err := cache.NewLRU[string, []byte](
		cfg.Cache.ContentCapacity,
		cfg.Cache.TTL,
	)
	if err != nil {
		return fmt.Errorf("create content cache: %w", err)
	}

	documentService.SetCaches(document.Caches{
		List:           listCache,
		Metadata:       metadataCache,
		Content:        contentCache,
		MaxContentSize: cfg.Cache.MaxContentSize,
	})

	logger.Info(
		"document caches initialized",
		"list_capacity", cfg.Cache.ListCapacity,
		"metadata_capacity", cfg.Cache.MetadataCapacity,
		"content_capacity", cfg.Cache.ContentCapacity,
		"max_content_size", cfg.Cache.MaxContentSize,
		"ttl", cfg.Cache.TTL.String(),
	)

	router := httptransport.NewRouter(authHandler, documentHandler)

	server := &http.Server{
		Addr:              cfg.HTTP.Addr,
		Handler:           router,
		ReadTimeout:       cfg.HTTP.ReadTimeout,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      cfg.HTTP.WriteTimeout,
		IdleTimeout:       cfg.HTTP.IdleTimeout,
		MaxHeaderBytes:    1 << 20,
	}

	serverErr := make(chan error, 1)

	go func() {
		logger.Info("starting HTTP server", "addr", server.Addr)
		serverErr <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("HTTP server: %w", err)
		}
		return nil
	case <-ctx.Done():
		logger.Info("shutdown signal received")
	}

	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		cfg.HTTP.ShutdownTimeout,
	)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		_ = server.Close()
		return fmt.Errorf("shutdown HTTP server: %w", err)
	}

	logger.Info("HTTP server stopped gracefully")
	return nil
}
