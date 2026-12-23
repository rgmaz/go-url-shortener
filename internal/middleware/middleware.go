package middleware

import (
	"log/slog"
	"net/http"
	"slices"
	"time"
)

type Middleware func(http.Handler) http.Handler

// Chain composes middlewares into a group and executes them from let to right.
//
// CHain(a, b, c)(h) executes: a -> b -> c -> h
func Chain(m ...Middleware) Middleware {
	return func(h http.Handler) http.Handler {
		for _, v := range slices.Backward(m) {
			h = v(h)
		}

		return h
	}
}

type wrappedWriter struct {
	http.ResponseWriter
	statusCode  int
	wroteHeader bool
}

func (w *wrappedWriter) WriteHeader(statusCode int) {
	if w.wroteHeader {
		return
	}
	w.wroteHeader = true
	w.statusCode = statusCode
	w.ResponseWriter.WriteHeader(statusCode)
}

func (w *wrappedWriter) Write(b []byte) (int, error) {
	if !w.wroteHeader {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(b)
}

// Logging is middleware that logs requests
func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		wrappedW := &wrappedWriter{
			statusCode:     http.StatusOK,
			ResponseWriter: w,
		}

		next.ServeHTTP(wrappedW, r)

		duration := time.Since(start)
		method := r.Method
		path := r.URL.Path
		status := http.StatusText(wrappedW.statusCode)
		requestIP := r.RemoteAddr

		slog.Info(
			"http request",
			"request ip", requestIP,
			"method", method,
			"path", path,
			"status", status,
			"duration", duration,
		)
	})
}
