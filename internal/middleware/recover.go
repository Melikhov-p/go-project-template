package middleware

import (
	"errors"
	"log/slog"
	"net/http"
)

// WithRecover превращает панику хендлера в ответ 500 и запись в лог.
func (m *Middleware) WithRecover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			rec := recover()
			if rec == nil {
				return
			}

			// http.ErrAbortHandler — штатный способ оборвать ответ, net/http сам его обработает.
			if err, ok := rec.(error); ok && errors.Is(err, http.ErrAbortHandler) {
				panic(rec)
			}

			m.logger.ErrorContext(r.Context(), "panic recovered",
				slog.String("request_id", RequestIDFromContext(r.Context())),
				slog.Any("panic", rec),
			)
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		}()

		next.ServeHTTP(w, r)
	})
}
