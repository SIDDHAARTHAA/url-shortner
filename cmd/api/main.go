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

	"github.com/siddhaarthaa/url-shortner/internal/cache"
	"github.com/siddhaarthaa/url-shortner/internal/config"
	"github.com/siddhaarthaa/url-shortner/internal/db"
	httpapi "github.com/siddhaarthaa/url-shortner/internal/http"
	httpmiddleware "github.com/siddhaarthaa/url-shortner/internal/http/middleware"
	"github.com/siddhaarthaa/url-shortner/internal/service"
	"github.com/siddhaarthaa/url-shortner/internal/store"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	bootCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := db.Open(bootCtx, cfg.PostgresDSN)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer pool.Close()

	redisClient, err := cache.Open(bootCtx, cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer redisClient.Close()

	urlRepo := store.NewURLRepository(pool)
	urlCache := cache.NewURLCache(redisClient)
	urlService := service.NewURLService(urlRepo, urlCache)
	handler := httpapi.NewHandler(urlService)
	rateLimit := httpmiddleware.NewRateLimiter(redisClient, 20, time.Minute)
	router := httpapi.NewRouter(handler, rateLimit)

	srv := &http.Server{
		Addr:    ":" + cfg.HTTPPort,
		Handler: router,
	}

	errCh := make(chan error, 1)

	go func() {
		logger.Info("api starting", "env", cfg.Env, "port", cfg.HTTPPort)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		logger.Info("shutdown requested")
	case err = <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			fmt.Fprintln(os.Stderr, fmt.Errorf("http server: %w", err))
			os.Exit(1)
		}
		return
	}

	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelShutdown()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		fmt.Fprintln(os.Stderr, fmt.Errorf("http shutdown: %w", err))
		os.Exit(1)
	}

	if err := <-errCh; err != nil && !errors.Is(err, http.ErrServerClosed) {
		fmt.Fprintln(os.Stderr, fmt.Errorf("http server: %w", err))
		os.Exit(1)
	}

	logger.Info("server stopped")
}
