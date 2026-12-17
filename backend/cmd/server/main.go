package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"sidenotes/backend/internal/dbconfig"
	"sidenotes/backend/internal/httpapi"
	"sidenotes/backend/migrations"
)

func main() {
	databaseURL := dbconfig.URL()

	pool, err := pgxpool.New(context.Background(), databaseURL)
	if err != nil {
		slog.Error("open database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := pool.Ping(ctx); err != nil {
		slog.Error("ping database", "error", err)
		os.Exit(1)
	}
	migrationCtx, migrationCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer migrationCancel()
	if err := migrations.Apply(migrationCtx, pool); err != nil {
		slog.Error("apply database migrations", "error", err)
		os.Exit(1)
	}
	if err := httpapi.EnsureInitialAdmin(migrationCtx, pool, os.Getenv("ADMIN_INITIAL_EMAIL"), os.Getenv("ADMIN_INITIAL_PASSWORD")); err != nil {
		slog.Error("initialize admin", "error", err)
		os.Exit(1)
	}

	server := &http.Server{
		Addr: envOr("HTTP_ADDR", ":8080"),
		Handler: httpapi.New(pool, httpapi.Config{
			MediaDir:      envOr("MEDIA_DIR", "./data/media"),
			PublicBaseURL: os.Getenv("PUBLIC_BASE_URL"),
			AppSecret:     os.Getenv("APP_SECRET"),
			SecureCookies: envOr("COOKIE_SECURE", "true") != "false",
		}),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	go func() {
		slog.Info("api listening", "address", server.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("serve", "error", err)
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	_ = server.Shutdown(shutdownCtx)
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
