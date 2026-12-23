package middleware_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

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
	RequestIP string `json:"request ip"`
	Method    string `json:"method"`
	Path      string `json:"path"`
	Status    string `json:"status"`
	Duration  int64  `json:"duration"`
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
			if entry.RequestIP != req.RemoteAddr {
				t.Errorf("request ip = %q, want %q", entry.RequestIP, req.RemoteAddr)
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
