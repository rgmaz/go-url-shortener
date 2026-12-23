package middleware

import (
	"context"
	"log/slog"
	"net/http"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/rgmaz/go-url-shortener/internal/helper"
)

type Middleware func(http.Handler) http.Handler

type wrappedWriter struct {
	http.ResponseWriter
	statusCode  int
	wroteHeader bool
}

type ctxKey string

const (
	RequestIDKey    ctxKey = "request_id"
	RequestIDHeader string = "X-Request-ID"
)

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
			"request_id", GetRequestID(r),
			"request_ip", requestIP,
			"method", method,
			"path", path,
			"status", status,
			"duration", duration,
		)
	})
}

// GetRequestID extracts and returns the request ID from the request context
func GetRequestID(r *http.Request) string {
	id, _ := r.Context().Value(RequestIDKey).(string)

	return id
}

// RequestID is middleware that adds a unique request ID to each request
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Check if request ID is a valid UUID and normalize it
		requestID := r.Header.Get(RequestIDHeader)
		if err := uuid.Validate(requestID); err != nil {
			requestID = uuid.NewString()
		} else if parsed, err := uuid.Parse(requestID); err != nil {
			requestID = uuid.NewString()
		} else {
			requestID = parsed.String()
		}

		// Add request ID to header and request context
		w.Header().Set(RequestIDHeader, requestID)
		ctx := context.WithValue(r.Context(), RequestIDKey, requestID)
		next.ServeHTTP(w, r.WithContext(ctx))

	})
}

// RecoverPanic is middleware that recovers from panics
func RecoverPanic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		wrappedW := &wrappedWriter{
			statusCode:     http.StatusOK,
			ResponseWriter: w,
		}

		defer func() {
			if err := recover(); err != nil {
				slog.Error(
					"recovered from panic",
					"request_id", GetRequestID(r),
					"error", err,
				)

				if wrappedW.wroteHeader {
					// The response has already started; do not append an
					// error body or attempt to change the status.
					return
				}

				wrappedW.Header().Set("Connection", "close")
				helper.JSONErrorResponse(wrappedW, http.StatusInternalServerError, "")
			}
		}()

		next.ServeHTTP(wrappedW, r)
	})
}
