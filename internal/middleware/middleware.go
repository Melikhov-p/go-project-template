// Package middleware содержит HTTP-middleware: request-id, логирование и перехват паник.
package middleware

import (
	"log/slog"
	"net/http"
)

// RequestIDHeader — заголовок, в котором передаётся идентификатор запроса.
const RequestIDHeader = "X-Request-ID"

type ctxKey struct{}

// Middleware объединяет middleware, которым нужен логгер.
type Middleware struct {
	logger *slog.Logger
}

// New создаёт Middleware.
func New(logger *slog.Logger) *Middleware {
	return &Middleware{logger: logger}
}

// Chain оборачивает h в middleware; первый в списке выполняется первым.
func Chain(h http.Handler, mws ...func(http.Handler) http.Handler) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}

	return h
}
