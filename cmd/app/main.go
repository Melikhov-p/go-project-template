// Command app — точка входа приложения.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/Melikhov-p/go-project-template/internal/app"
	"github.com/Melikhov-p/go-project-template/internal/config"
)

func main() {
	if err := run(); err != nil {
		// Логгер приложения мог не успеть создаться, поэтому здесь отдельный минимальный.
		slog.New(slog.NewTextHandler(os.Stderr, nil)).Error("application failed", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	a, err := app.New(cfg)
	if err != nil {
		return fmt.Errorf("init app: %w", err)
	}

	return a.Run(ctx)
}
