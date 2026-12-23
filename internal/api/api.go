package api

import (
	"net/http"
	"strings"

	"github.com/rgmaz/go-url-shortener/internal/helper"
)

func newSubrouter(parent *http.ServeMux, prefix string) *http.ServeMux {
	sub := http.NewServeMux()

	prefix = strings.TrimSuffix(prefix, "/")
	parent.Handle(prefix+"/", http.StripPrefix(prefix, sub))

	return sub
}

// Mount returns a servemux with registers API routes
func Mount() *http.ServeMux {
	mux := http.NewServeMux()

	// health endpoint for basic server connectivity testing
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		helper.JSONResponse(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	return mux
}
