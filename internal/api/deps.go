package api

import (
	"context"
	"log/slog"
)

// Config carries the runtime configuration the API layer needs.
type Config struct {
	DatabaseURL   string
	SecureCookies bool
}

// Deps holds the long-lived dependencies shared by all handlers.
type Deps struct {
	Cfg    Config
	Logger *slog.Logger
}

// BuildDeps constructs the shared dependencies (DB pool, stores, ...).
func BuildDeps(ctx context.Context, cfg Config, logger *slog.Logger) (*Deps, error) {
	return &Deps{Cfg: cfg, Logger: logger}, nil
}

// Close releases held resources.
func (d *Deps) Close() {}
