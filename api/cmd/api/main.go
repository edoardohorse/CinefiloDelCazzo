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

	"github.com/cinefilodelcazzo/api/internal"
	"github.com/cinefilodelcazzo/api/internal/config"
	"github.com/cinefilodelcazzo/api/internal/films"
	"github.com/cinefilodelcazzo/api/internal/tmdb"
)

func main() {
	if err := run(); err != nil {
		slog.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := internal.OpenDB(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	repo := films.NewRepo(pool, cfg.BasePath)
	if n, err := repo.BackfillSlugs(ctx); err != nil {
		return fmt.Errorf("backfill slugs: %w", err)
	} else if n > 0 {
		slog.Info("backfilled film slugs", "films", n)
	}

	lookup := tmdb.New(cfg.TMDBToken)
	if !lookup.Configured() {
		slog.Warn("TMDB_API_TOKEN not set: title autocomplete disabled")
	}
	if cfg.DevUser != "" {
		slog.Warn("DEV_USER set: authentication is bypassed", "user", cfg.DevUser)
	}
	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           internal.NewRouter(repo, lookup, cfg.TrustedProxies, cfg.DevUser),
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdown)
	}()
	slog.Info("listening", "addr", srv.Addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
