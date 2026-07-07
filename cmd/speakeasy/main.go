package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/raceordie690/speakeasy/internal/api"
)

type config struct {
	Addr        string
	DatabaseURL string
	Env         string // "dev" or "prod"
}

func loadConfig() config {
	cfg := config{
		Addr:        ":8080",
		DatabaseURL: os.Getenv("DATABASE_URL"),
		Env:         "dev",
	}
	if v := os.Getenv("SPEAKEASY_ADDR"); v != "" {
		cfg.Addr = v
	}
	if v := os.Getenv("SPEAKEASY_ENV"); v != "" {
		cfg.Env = v
	}
	return cfg
}

func main() {
	migrateOnly := flag.Bool("migrate-only", false, "apply migrations and seed data, then exit")
	flag.Parse()
	cfg := loadConfig()

	logLevel := slog.LevelDebug
	if cfg.Env == "prod" {
		logLevel = slog.LevelInfo
	}
	logger := slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{Level: logLevel}))
	slog.SetDefault(logger)

	if err := run(cfg, logger, *migrateOnly); err != nil {
		logger.Error("server exited", "error", err)
		os.Exit(1)
	}
}

func run(cfg config, logger *slog.Logger, migrateOnly bool) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	deps, err := api.BuildDeps(ctx, api.Config{
		DatabaseURL:   cfg.DatabaseURL,
		SecureCookies: cfg.Env == "prod",
	}, logger)
	if err != nil {
		return err
	}
	defer deps.Close()

	if migrateOnly {
		logger.Info("migrations and seed data applied")
		return nil
	}

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           api.NewRouter(deps),
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("listening", "addr", cfg.Addr, "env", cfg.Env)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		logger.Info("shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil && !errors.Is(err, context.DeadlineExceeded) {
			return err
		}
		return nil
	}
}
