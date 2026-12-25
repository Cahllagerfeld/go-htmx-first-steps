package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func TestRoutes(t *testing.T) {
	e := New(fstest.MapFS{"app.css": {Data: []byte("body{}")}})

	tests := []struct {
		path     string
		status   int
		contains string
		fragment bool
	}{
		{path: "/", status: http.StatusOK, contains: "<html"},
		{path: "/uptime", status: http.StatusOK, contains: `hx-get="/uptime"`, fragment: true},
		{path: "/static/app.css", status: http.StatusOK, contains: "body{}"},
		{path: "/missing", status: http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tt.path, nil))

			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d", rec.Code, tt.status)
			}
			body := rec.Body.String()
			if !strings.Contains(body, tt.contains) {
				t.Errorf("body does not contain %q:\n%s", tt.contains, body)
			}
			if tt.fragment && strings.Contains(body, "<html") {
				t.Errorf("expected a fragment, got a full page:\n%s", body)
			}
		})
	}
}
