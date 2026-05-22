package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/siddhaarthaa/url-shortner/internal/config"
	"github.com/siddhaarthaa/url-shortner/internal/db"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		// In Go, main is the right place to exit the process.
		// Deep code should return errors instead of calling os.Exit or panic.
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := db.Open(ctx, cfg.PostgresDSN)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer pool.Close()
	
	fmt.Printf("env=%s port=%s redis=%s\n", cfg.Env, cfg.HTTPPort, cfg.RedisAddr)
}