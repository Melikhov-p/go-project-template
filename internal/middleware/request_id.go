package middleware

import (
	"context"
	"encoding/hex"
	"net/http"
)

// RequestIDFromContext возвращает идентификатор запроса, положенный WithRequestID.
func RequestIDFromContext(ctx context.Context) string {
	id, _ := ctx.Value(ctxKey{}).(string)

	return id
}

// WithRequestID берёт идентификатор из заголовка или генерирует новый, кладёт его в контекст и ответ.
func (m *Middleware) WithRequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get(RequestIDHeader)
		if id == "" {
			id = newRequestID()
		}

		w.Header().Set(RequestIDHeader, id)
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxKey{}, id)))
	})
}

func newRequestID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b) // crypto/rand.Read не возвращает ошибку с Go 1.24

	return hex.EncodeToString(b)
}
