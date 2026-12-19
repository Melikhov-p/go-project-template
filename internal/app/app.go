// Package app собирает приложение и управляет его жизненным циклом.
package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/Melikhov-p/go-project-template/internal/config"
	"github.com/Melikhov-p/go-project-template/internal/middleware"
)

// App — корень приложения.
type App struct {
	di     *diContainer
	logger *slog.Logger
	server *http.Server
}

// New создаёт приложение и инициализирует его зависимости.
func New(cfg *config.Config) (*App, error) {
	a := &App{di: newDIContainer(cfg)}

	l, err := a.di.Logger()
	if err != nil {
		return nil, fmt.Errorf("init logger: %w", err)
	}

	a.logger = l
	a.initHTTPServer()

	return a, nil
}

func (a *App) initHTTPServer() {
	cfg := a.di.cfg.HTTP

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	// Сюда монтируются роуты api: mux.Handle("/api/v1/", ...).

	mw := middleware.New(a.logger)

	a.server = &http.Server{
		Addr: cfg.Address(),
		Handler: middleware.Chain(mux,
			mw.WithRequestID,
			mw.WithRecover,
			mw.WithLogging,
		),
		ReadHeaderTimeout: cfg.ReadHeaderTimeout,
		ReadTimeout:       cfg.ReadTimeout,
		WriteTimeout:      cfg.WriteTimeout,
		IdleTimeout:       cfg.IdleTimeout,
	}

	a.di.closer.Add("http server", a.server.Shutdown)
}

// Run запускает приложение и блокируется до отмены ctx или ошибки сервера,
// после чего закрывает ресурсы в порядке LIFO в пределах shutdown_timeout.
func (a *App) Run(ctx context.Context) error {
	errCh := make(chan error, 1)

	go func() {
		a.logger.InfoContext(ctx, "http server started", slog.String("addr", a.server.Addr))

		if err := a.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- fmt.Errorf("http server: %w", err)
		}

		close(errCh)
	}()

	var runErr error

	select {
	case <-ctx.Done():
		a.logger.InfoContext(ctx, "shutdown signal received")
	case runErr = <-errCh:
	}

	// ctx уже отменён, поэтому для закрытия нужен свой контекст с таймаутом.
	closeCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), a.di.cfg.HTTP.ShutdownTimeout)
	defer cancel()

	if err := a.di.closer.Close(closeCtx); err != nil {
		runErr = errors.Join(runErr, fmt.Errorf("shutdown: %w", err))
	}

	return runErr
}
