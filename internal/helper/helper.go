package helper

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
)

// IsEmptyString returns true is a string is empty
func IsEmptyString(s string) bool {
	return strings.TrimSpace(s) == ""
}

// JSONResponse responds to an HTTP request with JSON
// setting the "content-type" header to "application/json"
func JSONResponse(w http.ResponseWriter, code int, data any) {
	w.Header().Set("Content-Type", "application/json")

	buf, err := json.Marshal(data)
	if err != nil {
		// TODO: include request ID in the log
		slog.Error("failed to write JSON response", "error", err)
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"Internal Server Error"}`))
		return
	}

	w.WriteHeader(code)
	w.Write(buf)
}

// JSONErrorResponse responds to an HTTP request with a standardised error format
//
// {"error": msg}
//
// If msg is empty, the status text of code is sent instead
func JSONErrorResponse(w http.ResponseWriter, code int, msg string) {
	errorMessage := msg
	if IsEmptyString(errorMessage) {
		errorMessage = http.StatusText(code)
	}

	JSONResponse(w, code, map[string]string{"error": errorMessage})
}
