package middleware_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/rgmaz/go-url-shortener/internal/middleware"
)

func TestChain(t *testing.T) {
	var order []string

	makeMW := func(name string) middleware.Middleware {
		return func(h http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				order = append(order, name+":before")
				h.ServeHTTP(w, r)
				order = append(order, name+":after")
			})
		}
	}

	finalhandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		order = append(order, "handler")
		w.WriteHeader(http.StatusOK)
	})

	handler := middleware.Chain(makeMW("a"), makeMW("b"), makeMW("c"))(finalhandler)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	want := []string{"a:before", "b:before", "c:before", "handler", "c:after", "b:after", "a:after"}

	if !slices.Equal(order, want) {
		t.Fatalf("order = %v, want %v", order, want)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
}

type logEntry struct {
	Msg       string `json:"msg"`
	Level     string `json:"level"`
	RequestID string `json:"request_id"`
	RequestIP string `json:"request_ip"`
	Method    string `json:"method"`
	Path      string `json:"path"`
	Status    string `json:"status"`
	Duration  int64  `json:"duration"`
	Error     string `json:"error"`
}

func captureSlog(t *testing.T) *bytes.Buffer {
	t.Helper()

	// Use a JSON logger for tests since JSON is easier to compare
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })

	return &buf
}

func decodeLogEntry(t *testing.T, buf *bytes.Buffer) logEntry {
	t.Helper()

	if got := bytes.Count(buf.Bytes(), []byte("\n")); got != 1 {
		t.Fatalf("log records = %d, want 1 (output: %q)", got, buf.String())
	}

	var entry logEntry
	if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
		t.Fatalf("unmarshal log entry %q: %v", buf.String(), err)
	}
	return entry
}

func TestLogging(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		target     string
		handler    http.Handler
		wantStatus string
		wantCode   int
	}{
		{
			name:   "explicit status",
			method: http.MethodGet,
			target: "/missing",
			handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				http.Error(w, "not found", http.StatusNotFound)
			}),
			wantStatus: "Not Found",
			wantCode:   http.StatusNotFound,
		},
		{
			name:   "implicit ok when writing body",
			method: http.MethodPost,
			target: "/links?q=1",
			handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				if _, err := w.Write([]byte(`{"ok":true}`)); err != nil {
					t.Errorf("write response: %v", err)
				}
			}),
			wantStatus: "OK",
			wantCode:   http.StatusOK,
		},
		{
			name:       "implicit ok when handler writes nothing",
			method:     http.MethodDelete,
			target:     "/links/abc",
			handler:    http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}),
			wantStatus: "OK",
			wantCode:   http.StatusOK,
		},
		{
			name:   "server error",
			method: http.MethodGet,
			target: "/boom",
			handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusInternalServerError)
			}),
			wantStatus: "Internal Server Error",
			wantCode:   http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf := captureSlog(t)

			req := httptest.NewRequest(tt.method, tt.target, nil)
			req.RemoteAddr = "192.0.2.1:4321"
			rec := httptest.NewRecorder()

			middleware.Logging(tt.handler).ServeHTTP(rec, req)

			if rec.Code != tt.wantCode {
				t.Fatalf("response status = %d, want %d", rec.Code, tt.wantCode)
			}

			entry := decodeLogEntry(t, buf)

			if entry.Level != "INFO" {
				t.Errorf("level = %q, want %q", entry.Level, "INFO")
			}
			if entry.Msg != "http request" {
				t.Errorf("msg = %q, want %q", entry.Msg, "http request")
			}
			if entry.RequestID != "" {
				t.Errorf("request_id = %q, want empty when RequestID middleware is not chained", entry.RequestID)
			}
			if entry.RequestIP != req.RemoteAddr {
				t.Errorf("request_ip = %q, want %q", entry.RequestIP, req.RemoteAddr)
			}
			if entry.Method != tt.method {
				t.Errorf("method = %q, want %q", entry.Method, tt.method)
			}
			if entry.Path != req.URL.Path {
				t.Errorf("path = %q, want %q", entry.Path, req.URL.Path)
			}
			if entry.Status != tt.wantStatus {
				t.Errorf("status = %q, want %q", entry.Status, tt.wantStatus)
			}
			if entry.Duration < 0 {
				t.Errorf("duration = %d, want >= 0", entry.Duration)
			}
		})
	}
}

func TestLoggingPassesThroughResponse(t *testing.T) {
	buf := captureSlog(t)

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("X-Test"); got != "yes" {
			t.Errorf("request header = %q, want %q", got, "yes")
		}
		w.Header().Set("X-Response", "ok")
		w.WriteHeader(http.StatusCreated)
		if _, err := w.Write([]byte("created")); err != nil {
			t.Errorf("write response: %v", err)
		}
	})

	req := httptest.NewRequest(http.MethodPost, "/links", nil)
	req.Header.Set("X-Test", "yes")
	rec := httptest.NewRecorder()

	middleware.Logging(handler).ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("response status = %d, want %d", rec.Code, http.StatusCreated)
	}
	if got := rec.Header().Get("X-Response"); got != "ok" {
		t.Fatalf("response header = %q, want %q", got, "ok")
	}
	if got := rec.Body.String(); got != "created" {
		t.Fatalf("response body = %q, want %q", got, "created")
	}

	entry := decodeLogEntry(t, buf)
	if entry.Status != "Created" {
		t.Errorf("logged status = %q, want %q", entry.Status, "Created")
	}
}

func TestLoggingRecordsFirstStatus(t *testing.T) {
	tests := []struct {
		name       string
		handler    http.Handler
		wantStatus string
		wantCode   int
		wantBody   string
	}{
		{
			name: "duplicate WriteHeader",
			handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusCreated)
				w.WriteHeader(http.StatusNotFound)
			}),
			wantStatus: "Created",
			wantCode:   http.StatusCreated,
		},
		{
			name: "WriteHeader after body write",
			handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				if _, err := w.Write([]byte("ok")); err != nil {
					t.Errorf("write response: %v", err)
				}
				w.WriteHeader(http.StatusNotFound)
			}),
			wantStatus: "OK",
			wantCode:   http.StatusOK,
			wantBody:   "ok",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf := captureSlog(t)

			req := httptest.NewRequest(http.MethodGet, "/links", nil)
			rec := httptest.NewRecorder()

			middleware.Logging(tt.handler).ServeHTTP(rec, req)

			if rec.Code != tt.wantCode {
				t.Fatalf("response status = %d, want %d", rec.Code, tt.wantCode)
			}
			if got := rec.Body.String(); got != tt.wantBody {
				t.Fatalf("response body = %q, want %q", got, tt.wantBody)
			}

			entry := decodeLogEntry(t, buf)
			if entry.Status != tt.wantStatus {
				t.Errorf("logged status = %q, want %q", entry.Status, tt.wantStatus)
			}
		})
	}
}

func TestRequestID(t *testing.T) {
	const canonicalID = "550e8400-e29b-41d4-a716-446655440000"

	tests := []struct {
		name     string
		incoming string
		want     string
	}{
		{name: "missing header generates id"},
		{name: "malformed header replaced", incoming: "not-a-uuid"},
		{name: "short header replaced", incoming: "1234"},
		{name: "whitespace-padded uuid replaced", incoming: " " + canonicalID + " "},
		{name: "valid uuid preserved", incoming: canonicalID, want: canonicalID},
		{name: "uppercase uuid normalized", incoming: strings.ToUpper(canonicalID), want: canonicalID},
		{name: "hyphenless uuid normalized", incoming: strings.ReplaceAll(canonicalID, "-", ""), want: canonicalID},
		{name: "urn uuid normalized", incoming: "urn:uuid:" + canonicalID, want: canonicalID},
		{name: "braced uuid normalized", incoming: "{" + canonicalID + "}", want: canonicalID},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var gotID, gotHeaderInHandler string
			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotID = middleware.GetRequestID(r)
				gotHeaderInHandler = w.Header().Get(middleware.RequestIDHeader)
				w.WriteHeader(http.StatusCreated)
			})

			req := httptest.NewRequest(http.MethodGet, "/links", nil)
			if tt.incoming != "" {
				req.Header.Set(middleware.RequestIDHeader, tt.incoming)
			}
			rec := httptest.NewRecorder()

			middleware.RequestID(handler).ServeHTTP(rec, req)

			respID := rec.Header().Get(middleware.RequestIDHeader)
			if respID == "" {
				t.Fatal("response X-Request-ID header is empty")
			}
			if err := uuid.Validate(respID); err != nil {
				t.Errorf("response X-Request-ID %q is not a valid UUID: %v", respID, err)
			}

			parsed, err := uuid.Parse(respID)
			if err != nil {
				t.Fatalf("parse response X-Request-ID %q: %v", respID, err)
			}
			if parsed.String() != respID {
				t.Errorf("response X-Request-ID = %q, want canonical %q", respID, parsed.String())
			}

			if gotID != respID {
				t.Errorf("context request id = %q, response header = %q", gotID, respID)
			}
			if gotHeaderInHandler != respID {
				t.Errorf("header seen by handler = %q, want %q", gotHeaderInHandler, respID)
			}

			if tt.want != "" {
				if respID != tt.want {
					t.Errorf("response X-Request-ID = %q, want %q", respID, tt.want)
				}
			} else if respID == tt.incoming {
				t.Errorf("response X-Request-ID = %q, want a newly generated id", respID)
			}

			if rec.Code != http.StatusCreated {
				t.Errorf("status = %d, want %d", rec.Code, http.StatusCreated)
			}
			if got := middleware.GetRequestID(req); got != "" {
				t.Errorf("original request context mutated: request id = %q", got)
			}
		})
	}
}

func TestLoggingWithRequestID(t *testing.T) {
	const canonicalID = "550e8400-e29b-41d4-a716-446655440000"

	tests := []struct {
		name     string
		incoming string
		want     string
	}{
		{name: "missing header generates id"},
		{name: "malformed header replaced", incoming: "not-a-uuid"},
		{name: "valid uuid preserved", incoming: canonicalID, want: canonicalID},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf := captureSlog(t)

			var handlerSeenID string
			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				handlerSeenID = middleware.GetRequestID(r)
				w.WriteHeader(http.StatusCreated)
			})

			req := httptest.NewRequest(http.MethodGet, "/links", nil)
			if tt.incoming != "" {
				req.Header.Set(middleware.RequestIDHeader, tt.incoming)
			}
			rec := httptest.NewRecorder()

			middleware.Chain(middleware.RequestID, middleware.Logging)(handler).ServeHTTP(rec, req)

			respID := rec.Header().Get(middleware.RequestIDHeader)
			if respID == "" {
				t.Fatal("response X-Request-ID header is empty")
			}
			if tt.want != "" && respID != tt.want {
				t.Errorf("response X-Request-ID = %q, want %q", respID, tt.want)
			}

			if handlerSeenID != respID {
				t.Errorf("handler request id = %q, want %q", handlerSeenID, respID)
			}

			entry := decodeLogEntry(t, buf)
			if entry.RequestID != respID {
				t.Errorf("logged request_id = %q, want %q", entry.RequestID, respID)
			}
			if entry.Status != "Created" {
				t.Errorf("logged status = %q, want %q", entry.Status, "Created")
			}
		})
	}
}

func TestRecoverPanicNoPanic(t *testing.T) {
	buf := captureSlog(t)

	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("X-Test", "yes")
		w.WriteHeader(http.StatusCreated)
		if _, err := w.Write([]byte("created")); err != nil {
			t.Errorf("write response: %v", err)
		}
	})

	req := httptest.NewRequest(http.MethodGet, "/ok", nil)
	rec := httptest.NewRecorder()

	middleware.RecoverPanic(handler).ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusCreated)
	}
	if got := rec.Body.String(); got != "created" {
		t.Fatalf("body = %q, want %q", got, "created")
	}
	if got := rec.Header().Get("X-Test"); got != "yes" {
		t.Fatalf("X-Test header = %q, want %q", got, "yes")
	}
	if got := rec.Header().Get("Connection"); got != "" {
		t.Errorf("Connection header = %q, want empty", got)
	}
	if buf.Len() != 0 {
		t.Errorf("log output = %q, want empty", buf.String())
	}
}

func TestRecoverPanic(t *testing.T) {
	tests := []struct {
		name     string
		panicVal any
	}{
		{name: "string panic", panicVal: "boom"},
		{name: "error panic", panicVal: errors.New("boom")},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf := captureSlog(t)

			handler := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
				panic(tt.panicVal)
			})

			req := httptest.NewRequest(http.MethodGet, "/panic", nil)
			rec := httptest.NewRecorder()

			middleware.RecoverPanic(handler).ServeHTTP(rec, req)

			if rec.Code != http.StatusInternalServerError {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
			}
			if got := rec.Header().Get("Content-Type"); got != "application/json" {
				t.Errorf("Content-Type = %q, want %q", got, "application/json")
			}
			if got := rec.Header().Get("Connection"); got != "close" {
				t.Errorf("Connection = %q, want %q", got, "close")
			}
			if got := rec.Body.String(); got != `{"error":"Internal Server Error"}` {
				t.Errorf("body = %q, want %q", got, `{"error":"Internal Server Error"}`)
			}

			entry := decodeLogEntry(t, buf)
			if entry.Level != "ERROR" {
				t.Errorf("level = %q, want %q", entry.Level, "ERROR")
			}
			if entry.Msg != "recovered from panic" {
				t.Errorf("msg = %q, want %q", entry.Msg, "recovered from panic")
			}
			if entry.Error != "boom" {
				t.Errorf("error = %q, want %q", entry.Error, "boom")
			}
			if entry.RequestID != "" {
				t.Errorf("request_id = %q, want empty when RequestID middleware is not chained", entry.RequestID)
			}
		})
	}
}

func TestRecoverPanicAfterResponseStarted(t *testing.T) {
	tests := []struct {
		name     string
		write    func(t *testing.T, w http.ResponseWriter)
		wantCode int
		wantBody string
	}{
		{
			name: "after WriteHeader",
			write: func(_ *testing.T, w http.ResponseWriter) {
				w.WriteHeader(http.StatusCreated)
			},
			wantCode: http.StatusCreated,
			wantBody: "",
		},
		{
			name: "after body write",
			write: func(t *testing.T, w http.ResponseWriter) {
				if _, err := w.Write([]byte("partial")); err != nil {
					t.Errorf("write response: %v", err)
				}
			},
			wantCode: http.StatusOK,
			wantBody: "partial",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buf := captureSlog(t)

			handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				tt.write(t, w)
				panic("boom")
			})

			req := httptest.NewRequest(http.MethodGet, "/panic", nil)
			rec := httptest.NewRecorder()

			middleware.RecoverPanic(handler).ServeHTTP(rec, req)

			if rec.Code != tt.wantCode {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantCode)
			}
			if got := rec.Body.String(); got != tt.wantBody {
				t.Errorf("body = %q, want %q without appended JSON error", got, tt.wantBody)
			}

			entry := decodeLogEntry(t, buf)
			if entry.Level != "ERROR" {
				t.Errorf("level = %q, want %q", entry.Level, "ERROR")
			}
			if entry.Msg != "recovered from panic" {
				t.Errorf("msg = %q, want %q", entry.Msg, "recovered from panic")
			}
			if entry.Error != "boom" {
				t.Errorf("error = %q, want %q", entry.Error, "boom")
			}
		})
	}
}

func TestRecoverPanicWithRequestID(t *testing.T) {
	buf := captureSlog(t)

	handler := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("boom")
	})

	req := httptest.NewRequest(http.MethodGet, "/panic", nil)
	rec := httptest.NewRecorder()

	middleware.Chain(middleware.RequestID, middleware.RecoverPanic)(handler).ServeHTTP(rec, req)

	respID := rec.Header().Get(middleware.RequestIDHeader)
	if respID == "" {
		t.Fatal("response X-Request-ID header is empty")
	}
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}

	entry := decodeLogEntry(t, buf)
	if entry.RequestID != respID {
		t.Errorf("logged request_id = %q, want %q", entry.RequestID, respID)
	}
}

func TestGetRequestID(t *testing.T) {
	tests := []struct {
		name string
		ctx  context.Context
		want string
	}{
		{
			name: "present",
			ctx:  context.WithValue(context.Background(), middleware.RequestIDKey, "request-123"),
			want: "request-123",
		},
		{
			name: "missing",
			ctx:  context.Background(),
			want: "",
		},
		{
			name: "wrong type",
			ctx:  context.WithValue(context.Background(), middleware.RequestIDKey, 123),
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequest(http.MethodGet, "/", nil).WithContext(tt.ctx)
			if got := middleware.GetRequestID(req); got != tt.want {
				t.Errorf("GetRequestID() = %q, want %q", got, tt.want)
			}
		})
	}
}
