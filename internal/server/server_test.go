package server

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Cahllagerfeld/go-htmx-first-steps/internal/store"
	"github.com/Cahllagerfeld/go-htmx-first-steps/internal/views"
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

func expectChanged(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	expect(t, rec, http.StatusNoContent)
	if got := rec.Header().Get("HX-Trigger"); got != "booksChanged" {
		t.Errorf("HX-Trigger = %q, want booksChanged", got)
	}
}

func addBook(t *testing.T, queries *store.Queries, title, author, status string) store.Book {
	t.Helper()
	b, err := queries.CreateBook(t.Context(), store.CreateBookParams{
		Title: title, Author: author, Status: status, Cover: "violet",
	})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func listBooks(t *testing.T, queries *store.Queries) []store.Book {
	t.Helper()
	books, err := queries.ListBooks(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return books
}

// bookForm returns valid form values with one of them changed.
func bookForm(key, value string) url.Values {
	form := url.Values{
		"title": {"Momo"}, "author": {"Michael Ende"}, "isbn": {"978-3-522-20255-8"},
		"status": {"reading"}, "notes": {"From Oma"}, "cover": {"petrol"},
	}
	form.Set(key, value)
	return form
}

func TestShelfFilters(t *testing.T) {
	h, queries := newTestServer(t)
	addBook(t, queries, "Über den Fluss", "Ann Ode", "read")
	addBook(t, queries, "Der Prozess", "Franz Kafka", "want")
	addBook(t, queries, "Das Schloss", "Franz Kafka", "read")

	tests := []struct {
		query string
		want  []string
	}{
		{"", []string{"Das Schloss", "Der Prozess", "Über den Fluss"}},
		{"?q=über", []string{"Über den Fluss"}},
		{"?q=ÜBER+ode", []string{"Über den Fluss"}},
		{"?q=kafka", []string{"Das Schloss", "Der Prozess"}},
		{"?q=kafka&status=read", []string{"Das Schloss"}},
		{"?status=want", []string{"Der Prozess"}},
		{"?status=reading", nil},
		{"?status=unknown", []string{"Das Schloss", "Der Prozess", "Über den Fluss"}},
		{"?q=%25", nil},
	}
	for _, tt := range tests {
		t.Run(tt.query, func(t *testing.T) {
			rec := request(h, "GET", "/"+tt.query, nil)
			expect(t, rec, http.StatusOK, "<html", `id="shelf"`)
			if got := strings.Count(rec.Body.String(), `id="book-`); got != len(tt.want) {
				t.Errorf("found %d books, want %d", got, len(tt.want))
			}
			expect(t, rec, http.StatusOK, tt.want...)
		})
	}
}

func TestCountsFollowTheQueryButNotTheStatus(t *testing.T) {
	books := []store.Book{
		{Title: "A", Author: "X", Status: "read"},
		{Title: "B", Author: "X", Status: "want"},
		{Title: "C", Author: "Y", Status: "read"},
	}
	shelf := filterBooks(books, views.Filter{Query: "x", Status: "want"})
	if len(shelf.Books) != 1 || shelf.Counts[""] != 2 || shelf.Counts["read"] != 1 || shelf.Counts["want"] != 1 {
		t.Errorf("got %d books and counts %v", len(shelf.Books), shelf.Counts)
	}
}

func TestCreateBook(t *testing.T) {
	h, queries := newTestServer(t)
	expectChanged(t, request(h, "POST", "/books", bookForm("title", "  <b>Momo</b> ")))

	want := store.Book{
		ID: 1, Title: "<b>Momo</b>", Author: "Michael Ende", ISBN: "9783522202558",
		Status: "reading", Notes: "From Oma", Cover: "petrol",
	}
	if books := listBooks(t, queries); len(books) != 1 || books[0] != want {
		t.Errorf("stored %+v, want only %+v", books, want)
	}
	expect(t, request(h, "GET", "/", nil), http.StatusOK, "&lt;b&gt;Momo&lt;/b&gt;")
}

func TestNewBookTakesTheNextColor(t *testing.T) {
	h, queries := newTestServer(t)
	checked := func(color string) string { return `value="` + color + `" checked` }

	expect(t, request(h, "GET", "/books/new", nil), http.StatusOK, checked("violet"))
	addBook(t, queries, "Momo", "Michael Ende", "read") // violet
	expect(t, request(h, "GET", "/books/new", nil), http.StatusOK, checked("ultramarine"))
}

func TestInvalidBookIsRejected(t *testing.T) {
	tests := []struct {
		key, value, message string
	}{
		{"title", "  ", "Enter a title"},
		{"title", strings.Repeat("ä", 301), "Use at most 300 characters"},
		{"author", "", "Enter an author"},
		{"isbn", "978-3-522-20255-9", "This ISBN is not valid"},
		{"status", "lost", "Choose one of the statuses"},
		{"cover", "beige", "Choose one of the colors"},
	}
	for _, tt := range tests {
		t.Run(tt.message, func(t *testing.T) {
			h, queries := newTestServer(t)
			existing := addBook(t, queries, "Existing", "Someone", "read")
			form := bookForm(tt.key, tt.value)

			expect(t, request(h, "POST", "/books", form), http.StatusUnprocessableEntity, tt.message, `hx-post="/books"`, "From Oma")
			expect(t, request(h, "PUT", "/books/1", form), http.StatusUnprocessableEntity, tt.message, `hx-put="/books/1"`, "From Oma")
			if books := listBooks(t, queries); len(books) != 1 || books[0] != existing {
				t.Errorf("books changed to %+v", books)
			}
		})
	}
}

func TestValidISBN(t *testing.T) {
	for isbn, want := range map[string]bool{
		"9783522202558": true,
		"9783522202559": false,
		"0306406152":    true,
		"080442957X":    true,
		"08044295X7":    false,
		"978352220255X": false,
		"123":           false,
		"":              false,
	} {
		if got := validISBN(isbn); got != want {
			t.Errorf("validISBN(%q) = %v, want %v", isbn, got, want)
		}
	}
}

func TestEditBook(t *testing.T) {
	h, queries := newTestServer(t)
	addBook(t, queries, "Existing", "Someone", "want")

	expect(t, request(h, "GET", "/books/1/edit", nil), http.StatusOK, `hx-put="/books/1"`, `value="Existing"`)
	expectChanged(t, request(h, "PUT", "/books/1", bookForm("title", "Renamed")))
	expectChanged(t, request(h, "PATCH", "/books/1/status", url.Values{"status": {"read"}}))

	want := store.Book{
		ID: 1, Title: "Renamed", Author: "Michael Ende", ISBN: "9783522202558",
		Status: "read", Notes: "From Oma", Cover: "petrol",
	}
	if books := listBooks(t, queries); books[0] != want {
		t.Errorf("stored %+v, want %+v", books[0], want)
	}
	expect(t, request(h, "PATCH", "/books/1/status", url.Values{"status": {"lost"}}), http.StatusUnprocessableEntity)
}

func TestDeleteBook(t *testing.T) {
	h, queries := newTestServer(t)
	addBook(t, queries, "Existing", "Someone", "want")

	for range 2 { // deleting twice is fine
		expectChanged(t, request(h, "DELETE", "/books/1", nil))
	}
	if books := listBooks(t, queries); len(books) != 0 {
		t.Errorf("books left: %+v", books)
	}
}

func TestErrors(t *testing.T) {
	h, _ := newTestServer(t)

	for _, r := range [][2]string{{"GET", "/books/99/edit"}, {"PUT", "/books/99"}, {"PATCH", "/books/99/status"}} {
		rec := request(h, r[0], r[1], bookForm("title", "Momo"))
		expect(t, rec, http.StatusNotFound, "no longer on your shelf")
		if got := rec.Header().Get("HX-Retarget"); got != "#flash" {
			t.Errorf("%s %s: HX-Retarget = %q, want #flash", r[0], r[1], got)
		}
	}
	expect(t, request(h, "GET", "/books/abc/edit", nil), http.StatusBadRequest)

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

	req := httptest.NewRequest("POST", "/books", strings.NewReader(bookForm("title", "Evil").Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	expect(t, rec, http.StatusForbidden)

	if books := listBooks(t, queries); len(books) != 0 {
		t.Errorf("cross-origin request created %+v", books)
	}
}
