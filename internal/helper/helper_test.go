package helper_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/rgmaz/go-url-shortener/internal/helper"
)

func TestJSONResponse(t *testing.T) {
	tests := []struct {
		name     string
		code     int
		data     any
		wantCode int
		wantData any
	}{
		{name: "valid struct", code: http.StatusOK, data: map[string]any{"foo": "bar"}, wantCode: http.StatusOK, wantData: map[string]any{"foo": "bar"}},
		{name: "invalid data", code: http.StatusOK, data: make(chan int), wantCode: http.StatusInternalServerError, wantData: map[string]any{"error": "Internal Server Error"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			helper.JSONResponse(rec, tt.code, tt.data)

			assertStatusCode(t, rec, tt.wantCode)
			assertJSONContentType(t, rec)
			assertResponseBody(t, rec, tt.wantData)
		})
	}
}

func TestJSONErrorResponse(t *testing.T) {
	tests := []struct {
		name     string
		code     int
		msg      string
		wantCode int
		wantBody map[string]any
	}{
		{
			name:     "custom error message",
			code:     http.StatusBadRequest,
			msg:      "invalid email",
			wantCode: http.StatusBadRequest,
			wantBody: map[string]any{"error": "invalid email"},
		},
		{
			name:     "empty message",
			code:     http.StatusNotFound,
			msg:      "",
			wantCode: http.StatusNotFound,
			wantBody: map[string]any{"error": http.StatusText(http.StatusNotFound)},
		},
		{
			name:     "whitespace message",
			code:     http.StatusUnauthorized,
			msg:      "   ",
			wantCode: http.StatusNotFound,
			wantBody: map[string]any{"error": http.StatusText(http.StatusUnauthorized)},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			helper.JSONErrorResponse(rec, tt.code, tt.msg)
		})
	}
}

func assertStatusCode(t testing.TB, rec *httptest.ResponseRecorder, wantCode int) {
	t.Helper()
	if rec.Result().StatusCode != wantCode {
		t.Fatalf("status code = %d, want %d", rec.Result().StatusCode, wantCode)
	}
}

func assertJSONContentType(t testing.TB, rec *httptest.ResponseRecorder) {
	t.Helper()

	if rec.Result().Header.Get("Content-Type") != "application/json" {
		t.Fatalf("Content-Type = %q, want \"application/json\"", rec.Result().Header.Get("Content-Type"))
	}
}

func assertResponseBody(t testing.TB, rec *httptest.ResponseRecorder, want any) {
	t.Helper()

	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("response is not valid JSON: %v (body: %s)", err, rec.Body.String())
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("body = %#v, want %#v", got, want)
	}
}
