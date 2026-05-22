package main

import (
	"fmt"
	"os"

	"github.com/siddhaarthaa/url-shortner/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		// In Go, main is the right place to exit the process.
		// Deep code should return errors instead of calling os.Exit or panic.
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Printf("env=%s port=%s redis=%s\n", cfg.Env, cfg.HTTPPort, cfg.RedisAddr)
}