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
	"github.com/cinefilodelcazzo/api/internal/push"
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
	pushes := &push.Handler{Store: push.NewRepo(pool), PublicKey: cfg.VAPIDPublicKey}
	if vapid := (push.VAPID{PublicKey: cfg.VAPIDPublicKey, PrivateKey: cfg.VAPIDPrivateKey, Subject: cfg.VAPIDSubject}); vapid.Configured() {
		rome, err := time.LoadLocation("Europe/Rome")
		if err != nil {
			return err
		}
		pushes.Job = &push.Job{Store: pushes.Store, Sender: vapid, Loc: rome, Hour: 9, BasePath: cfg.BasePath, Now: time.Now}
		go pushes.Job.Run(ctx)
	} else {
		slog.Warn("VAPID keys not set: push notifications disabled")
	}
	if cfg.DevUser != "" {
		slog.Warn("DEV_USER set: authentication is bypassed", "user", cfg.DevUser)
	}
	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           internal.NewRouter(repo, lookup, pushes, cfg.TrustedProxies, cfg.DevUser),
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
