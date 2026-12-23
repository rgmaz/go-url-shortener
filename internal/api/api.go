package api

import (
	"net/http"
	"strings"
)

func newSubrouter(parent *http.ServeMux, prefix string) *http.ServeMux {
	sub := http.NewServeMux()

	prefix = strings.TrimSuffix(prefix, "/")
	parent.Handle(prefix+"/", http.StripPrefix(prefix, sub))

	return sub
}
