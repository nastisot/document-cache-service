package http

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRouter_MethodNotAllowed(t *testing.T) {
	router := NewRouter(&AuthHandler{}, &DocumentHandler{})

	tests := []struct {
		method string
		path   string
		allow  string
	}{
		{http.MethodGet, "/api/register", "POST"},
		{http.MethodGet, "/api/auth", "POST"},
		{http.MethodPost, "/api/auth/token", "DELETE"},
		{http.MethodPut, "/api/docs", "GET, HEAD, POST"},
		{http.MethodPatch, "/api/docs/id", "GET, HEAD, DELETE"},
		{http.MethodHead, "/api/register", "POST"},
	}

	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			recorder := httptest.NewRecorder()

			router.ServeHTTP(recorder, req)

			if recorder.Code != http.StatusMethodNotAllowed {
				t.Fatalf("unexpected status: %d", recorder.Code)
			}

			if got := recorder.Header().Get("Allow"); got != tt.allow {
				t.Fatalf("Allow = %q, want %q", got, tt.allow)
			}

			if tt.method == http.MethodHead {
				if recorder.Body.Len() != 0 {
					t.Fatal("HEAD must not return a response body")
				}
				return
			}

			var response apiResponse

			if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
				t.Fatal(err)
			}

			if response.Error == nil ||
				response.Error.Code != http.StatusMethodNotAllowed || response.Error.Text != "method not allowed" {
				t.Fatalf("unexpected response: %s", recorder.Body.String())
			}
		})
	}
}
