package middleware_test

import (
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
