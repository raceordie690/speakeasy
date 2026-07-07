package api

import (
	"context"
	"errors"
	"log/slog"

	"github.com/raceordie690/speakeasy/internal/assistant"
	"github.com/raceordie690/speakeasy/internal/seed"
	"github.com/raceordie690/speakeasy/internal/store"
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
	Store  *store.Store
	// Assistant is nil when no ANTHROPIC_API_KEY is configured; the
	// assistant endpoints then answer 503 and the UI hides the features.
	Assistant assistant.Client
}

// BuildDeps constructs the shared dependencies: DB pool (running migrations)
// and the seed driver library.
func BuildDeps(ctx context.Context, cfg Config, logger *slog.Logger) (*Deps, error) {
	if cfg.DatabaseURL == "" {
		return nil, errors.New("DATABASE_URL is required")
	}
	st, err := store.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, err
	}
	if err := seed.Apply(ctx, st); err != nil {
		st.Close()
		return nil, err
	}
	return &Deps{Cfg: cfg, Logger: logger, Store: st, Assistant: assistant.NewFromEnv()}, nil
}

// Close releases held resources.
func (d *Deps) Close() {
	if d.Store != nil {
		d.Store.Close()
	}
}
