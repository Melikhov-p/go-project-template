package middleware_test

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/Melikhov-p/go-project-template/internal/middleware"
)

func newMiddleware(buf *bytes.Buffer) *middleware.Middleware {
	return middleware.New(slog.New(slog.NewTextHandler(buf, nil)))
}

func TestWithRequestID(t *testing.T) {
	t.Parallel()

	m := newMiddleware(&bytes.Buffer{})

	var seen string

	h := m.WithRequestID(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		seen = middleware.RequestIDFromContext(r.Context())
	}))

	t.Run("генерирует", func(t *testing.T) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

		require.NotEmpty(t, seen)
		require.Equal(t, seen, rec.Header().Get(middleware.RequestIDHeader))
	})

	t.Run("берёт из заголовка", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.Header.Set(middleware.RequestIDHeader, "abc")

		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		require.Equal(t, "abc", seen)
		require.Equal(t, "abc", rec.Header().Get(middleware.RequestIDHeader))
	})
}

func TestWithLogging(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer

	h := newMiddleware(&buf).WithLogging(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTeapot)
		_, _ = w.Write([]byte("hi"))
	}))

	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/x", nil))

	out := buf.String()
	require.Contains(t, out, "path=/x")
	require.Contains(t, out, "status=418")
	require.Contains(t, out, "size=2")
}

func TestWithRecover(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer

	h := newMiddleware(&buf).WithRecover(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("boom")
	}))

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	require.Equal(t, http.StatusInternalServerError, rec.Code)
	require.Contains(t, buf.String(), "boom")
}

func TestChain_Order(t *testing.T) {
	t.Parallel()

	var order []string

	mk := func(name string) func(http.Handler) http.Handler {
		return func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				order = append(order, name)
				next.ServeHTTP(w, r)
			})
		}
	}

	h := middleware.Chain(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		order = append(order, "handler")
	}), mk("a"), mk("b"))

	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))

	require.Equal(t, []string{"a", "b", "handler"}, order)
}
