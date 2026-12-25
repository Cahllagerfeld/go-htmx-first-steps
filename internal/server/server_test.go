package server

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Cahllagerfeld/go-htmx/internal/store"
)

func newTestServer(t *testing.T) (http.Handler, *store.Queries) {
	t.Helper()
	db, err := store.Open(t.Context(), filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })

	queries := store.New(db)
	return New(fstest.MapFS{"app.css": {Data: []byte("body{}")}}, queries), queries
}

// request sends an htmx request, with form as the body if it is not nil.
func request(h http.Handler, method, path string, form url.Values) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(form.Encode()))
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	req.Header.Set("HX-Request", "true")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func expect(t *testing.T, rec *httptest.ResponseRecorder, status int, contains ...string) {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status = %d, want %d\n%s", rec.Code, status, rec.Body)
	}
	for _, want := range contains {
		if !strings.Contains(rec.Body.String(), want) {
			t.Errorf("body does not contain %q:\n%s", want, rec.Body)
		}
	}
}

func createExample(t *testing.T, queries *store.Queries) store.Monitor {
	t.Helper()
	m, err := queries.CreateMonitor(t.Context(), store.CreateMonitorParams{
		Name: "Example", URL: "https://example.com", IntervalSeconds: 60,
	})
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func monitorForm(name, rawURL, interval string) url.Values {
	return url.Values{"name": {name}, "url": {rawURL}, "interval": {interval}}
}

func TestPages(t *testing.T) {
	h, queries := newTestServer(t)
	createExample(t, queries)

	expect(t, request(h, "GET", "/", nil), http.StatusOK, "<html", "https://example.com", "every 1 min")
	expect(t, request(h, "GET", "/static/app.css", nil), http.StatusOK, "body{}")

	rec := request(h, "GET", "/uptime", nil)
	expect(t, rec, http.StatusOK, `hx-get="/uptime"`)
	if strings.Contains(rec.Body.String(), "<html") {
		t.Error("/uptime returned a full page instead of a fragment")
	}
}

func TestCreateMonitor(t *testing.T) {
	h, queries := newTestServer(t)

	rec := request(h, "POST", "/monitors", monitorForm("  <b>Blog</b> ", "https://example.com/blog", "300"))
	expect(t, rec, http.StatusOK, `hx-target="#monitors"`, "&lt;b&gt;Blog&lt;/b&gt;", "every 5 min")

	monitors, err := queries.ListMonitors(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	want := store.Monitor{ID: 1, Name: "<b>Blog</b>", URL: "https://example.com/blog", IntervalSeconds: 300}
	if len(monitors) != 1 || monitors[0] != want {
		t.Errorf("stored %+v, want only %+v", monitors, want)
	}
}

func TestInvalidMonitorIsRejected(t *testing.T) {
	tests := []struct {
		name    string
		form    url.Values
		message string
	}{
		{"blank name", monitorForm("  ", "https://example.com", "60"), "Enter a name"},
		{"long name", monitorForm(strings.Repeat("ä", 101), "https://example.com", "60"), "Use at most 100 characters"},
		{"missing scheme", monitorForm("Blog", "example.com", "60"), "Enter a full URL"},
		{"other scheme", monitorForm("Blog", "javascript:alert(1)", "60"), "Enter a full URL"},
		{"no host", monitorForm("Blog", "https://:443", "60"), "Enter a full URL"},
		{"unknown interval", monitorForm("Blog", "https://example.com", "1"), "Choose one of the intervals"},
		{"empty form", url.Values{}, "Enter a name"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, queries := newTestServer(t)
			existing := createExample(t, queries)

			expect(t, request(h, "POST", "/monitors", tt.form), http.StatusUnprocessableEntity, tt.message, `hx-post="/monitors"`)
			expect(t, request(h, "PUT", "/monitors/1", tt.form), http.StatusUnprocessableEntity, tt.message, `hx-put="/monitors/1"`)

			monitors, err := queries.ListMonitors(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			if len(monitors) != 1 || monitors[0] != existing {
				t.Errorf("monitors changed to %+v", monitors)
			}
		})
	}
}

func TestEditMonitor(t *testing.T) {
	h, queries := newTestServer(t)
	createExample(t, queries)

	expect(t, request(h, "GET", "/monitors/1/edit", nil), http.StatusOK, `hx-put="/monitors/1"`, `value="Example"`)
	expect(t, request(h, "PUT", "/monitors/1", monitorForm("Renamed", "http://localhost:3000", "30")), http.StatusOK, "Renamed")
	expect(t, request(h, "GET", "/monitors/1", nil), http.StatusOK, "Renamed", "http://localhost:3000", "every 30 s")
}

func TestDeleteMonitor(t *testing.T) {
	h, queries := newTestServer(t)
	createExample(t, queries)

	for range 2 { // deleting twice is fine
		rec := request(h, "DELETE", "/monitors/1", nil)
		expect(t, rec, http.StatusOK)
		if rec.Body.Len() != 0 {
			t.Errorf("expected an empty body, got %q", rec.Body)
		}
	}
	expect(t, request(h, "GET", "/monitors/1", nil), http.StatusNotFound)
}

func TestErrors(t *testing.T) {
	h, _ := newTestServer(t)

	for _, method := range []string{"GET", "PUT"} {
		rec := request(h, method, "/monitors/99", monitorForm("Blog", "https://example.com", "60"))
		expect(t, rec, http.StatusNotFound, "This monitor no longer exists")
		if got := rec.Header().Get("HX-Retarget"); got != "#flash" {
			t.Errorf("%s: HX-Retarget = %q, want #flash", method, got)
		}
	}
	expect(t, request(h, "GET", "/monitors/abc", nil), http.StatusBadRequest)

	// A normal page load gets a full error page.
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/missing", nil))
	expect(t, rec, http.StatusNotFound, "<html", "Not Found")
	if rec.Header().Get("HX-Retarget") != "" {
		t.Error("full page load should not be retargeted")
	}
}

func TestCrossOriginWritesAreBlocked(t *testing.T) {
	h, queries := newTestServer(t)

	req := httptest.NewRequest("POST", "/monitors", strings.NewReader(monitorForm("Evil", "https://example.com", "60").Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	expect(t, rec, http.StatusForbidden)

	if monitors, _ := queries.ListMonitors(t.Context()); len(monitors) != 0 {
		t.Errorf("cross-origin request created %+v", monitors)
	}
}
