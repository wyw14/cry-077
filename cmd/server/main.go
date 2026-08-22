package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/wyw14/cry-077/internal/application"
	"github.com/wyw14/cry-077/internal/config"
	"github.com/wyw14/cry-077/internal/platform"
	"github.com/wyw14/cry-077/internal/repository/memory"
	"github.com/wyw14/cry-077/internal/repository/postgres"
	"github.com/wyw14/cry-077/internal/service"
	httptransport "github.com/wyw14/cry-077/internal/transport/http"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type closableRepository interface {
	application.Repository
	Close()
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	logger, err := newLogger(cfg.LogLevel)
	if err != nil {
		return err
	}
	defer logger.Sync()
	rootContext, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	repository, closer, ready, err := openRepository(rootContext, cfg)
	if err != nil {
		return err
	}
	if closer != nil {
		defer closer.Close()
	}
	files, err := platform.NewLocalFileStore(cfg.AttachmentRoot)
	if err != nil {
		return err
	}
	notifier := platform.NewLocalNotifier()
	clock := platform.SystemUTC()
	indexer := platform.NewLocalSearchIndexer()
	glyphs := service.NewGlyphService(repository, indexer, clock)
	annotations := service.NewAnnotationService(repository, notifier, clock)
	reviews := service.NewReviewService(repository, notifier, clock)
	history := service.NewHistoryService(repository, clock)
	search := service.NewSearchService(repository)
	projects := service.NewProjectService(repository, notifier, clock)
	exports := service.NewExportService(repository, files, platform.LocalExportEncoder{}, clock)
	handler := httptransport.NewHandler(glyphs, annotations, reviews, history, search, projects, exports)
	router := httptransport.NewRouter(handler, logger, httptransport.RouterConfig{AllowedOrigins: cfg.AllowedOrigins, RequestTimeout: cfg.RequestTimeout, Ready: ready})
	server := &http.Server{Addr: cfg.HTTPAddress, Handler: router, ReadHeaderTimeout: cfg.RequestTimeout, ReadTimeout: cfg.RequestTimeout, WriteTimeout: cfg.RequestTimeout * 2, IdleTimeout: cfg.RequestTimeout * 8}
	serverErrors := make(chan error, 1)
	go func() {
		logger.Info("server listening", zap.String("address", cfg.HTTPAddress), zap.String("storage", cfg.StorageMode))
		serverErrors <- server.ListenAndServe()
	}()
	select {
	case <-rootContext.Done():
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	}
	shutdownContext, shutdown := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer shutdown()
	return server.Shutdown(shutdownContext)
}

func openRepository(ctx context.Context, cfg config.Config) (application.Repository, closableRepository, func() bool, error) {
	if cfg.StorageMode == "memory" {
		repository := memory.New()
		return repository, nil, func() bool { return true }, nil
	}
	repository, err := postgres.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, nil, nil, err
	}
	if err := repository.MigrateFile(ctx, "migrations/0001_init.sql"); err != nil {
		repository.Close()
		return nil, nil, nil, err
	}
	return repository, repository, func() bool { return ctx.Err() == nil }, nil
}

func newLogger(level string) (*zap.Logger, error) {
	config := zap.NewProductionConfig()
	parsed, err := zapcore.ParseLevel(level)
	if err != nil {
		return nil, fmt.Errorf("invalid LOG_LEVEL: %w", err)
	}
	config.Level.SetLevel(parsed)
	return config.Build()
}
