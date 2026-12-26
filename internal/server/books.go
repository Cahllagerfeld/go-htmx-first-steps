package server

import (
	"database/sql"
	"errors"
	"net/http"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/labstack/echo/v5"

	"github.com/Cahllagerfeld/go-htmx-first-steps/internal/store"
	"github.com/Cahllagerfeld/go-htmx-first-steps/internal/views"
)

const maxTextLength = 300

var errBookNotFound = echo.NewHTTPError(http.StatusNotFound, "This book is no longer on your shelf")

// home always renders the full page. htmx requests pick the shelf out of it.
func (h *handler) home(c *echo.Context) error {
	books, err := h.queries.ListBooks(c.Request().Context())
	if err != nil {
		return err
	}
	filter := views.Filter{Query: strings.TrimSpace(c.QueryParam("q"))}
	if status := c.QueryParam("status"); validStatus(status) {
		filter.Status = status
	}
	return render(c, http.StatusOK, views.Home(filterBooks(books, filter)))
}

// filterBooks searches in Go rather than in SQL because SQLite only ignores
// case for ASCII letters, so "über" would not find "Über".
func filterBooks(books []store.Book, filter views.Filter) views.Shelf {
	shelf := views.Shelf{Filter: filter, Counts: map[string]int{}}
	words := strings.Fields(strings.ToLower(filter.Query))

	for _, b := range books {
		text := strings.ToLower(b.Title + " " + b.Author)
		if slices.ContainsFunc(words, func(w string) bool { return !strings.Contains(text, w) }) {
			continue
		}
		shelf.Counts[""]++
		shelf.Counts[b.Status]++
		if filter.Status == "" || filter.Status == b.Status {
			shelf.Books = append(shelf.Books, b)
		}
	}
	return shelf
}

func (h *handler) newBook(c *echo.Context) error {
	last, err := h.queries.GetLastCover(c.Request().Context())
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	return render(c, http.StatusOK, views.BookFormView(views.BookForm{
		Status: views.Statuses[0].Key,
		Cover:  views.NextCoverColor(last).Key,
	}))
}

func (h *handler) createBook(c *echo.Context) error {
	form := parseBookForm(c)
	if !form.Valid() {
		return render(c, http.StatusUnprocessableEntity, views.BookFormView(form))
	}

	_, err := h.queries.CreateBook(c.Request().Context(), store.CreateBookParams{
		Title:  form.Title,
		Author: form.Author,
		ISBN:   form.ISBN,
		Status: form.Status,
		Notes:  form.Notes,
		Cover:  form.Cover,
	})
	if err != nil {
		return err
	}
	return booksChanged(c)
}

func (h *handler) editBook(c *echo.Context) error {
	id, err := echo.PathParam[int64](c, "id")
	if err != nil {
		return err
	}
	b, err := h.queries.GetBook(c.Request().Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		return errBookNotFound
	}
	if err != nil {
		return err
	}
	return render(c, http.StatusOK, views.BookFormView(views.BookForm{
		ID:     b.ID,
		Title:  b.Title,
		Author: b.Author,
		ISBN:   b.ISBN,
		Status: b.Status,
		Notes:  b.Notes,
		Cover:  b.Cover,
	}))
}

func (h *handler) updateBook(c *echo.Context) error {
	id, err := echo.PathParam[int64](c, "id")
	if err != nil {
		return err
	}
	form := parseBookForm(c)
	form.ID = id
	if !form.Valid() {
		return render(c, http.StatusUnprocessableEntity, views.BookFormView(form))
	}

	updated, err := h.queries.UpdateBook(c.Request().Context(), store.UpdateBookParams{
		ID:     id,
		Title:  form.Title,
		Author: form.Author,
		ISBN:   form.ISBN,
		Status: form.Status,
		Notes:  form.Notes,
		Cover:  form.Cover,
	})
	if err != nil {
		return err
	}
	if updated == 0 {
		return errBookNotFound
	}
	return booksChanged(c)
}

func (h *handler) updateBookStatus(c *echo.Context) error {
	id, err := echo.PathParam[int64](c, "id")
	if err != nil {
		return err
	}
	status := c.FormValue("status")
	if !validStatus(status) {
		return echo.NewHTTPError(http.StatusUnprocessableEntity, "Choose one of the statuses")
	}

	updated, err := h.queries.UpdateBookStatus(c.Request().Context(), store.UpdateBookStatusParams{ID: id, Status: status})
	if err != nil {
		return err
	}
	if updated == 0 {
		return errBookNotFound
	}
	return booksChanged(c)
}

// deleteBook also succeeds if the book is already gone.
func (h *handler) deleteBook(c *echo.Context) error {
	id, err := echo.PathParam[int64](c, "id")
	if err != nil {
		return err
	}
	if err := h.queries.DeleteBook(c.Request().Context(), id); err != nil {
		return err
	}
	return booksChanged(c)
}

// previewCover renders the cover for values that are still being typed.
func (h *handler) previewCover(c *echo.Context) error {
	return render(c, http.StatusOK, views.Cover(
		strings.TrimSpace(c.QueryParam("title")),
		strings.TrimSpace(c.QueryParam("author")),
		c.QueryParam("status"),
		c.QueryParam("cover"),
	))
}

// booksChanged tells the page to reload the shelf and to close the dialog.
func booksChanged(c *echo.Context) error {
	c.Response().Header().Set("HX-Trigger", "booksChanged")
	return c.NoContent(http.StatusNoContent)
}

func parseBookForm(c *echo.Context) views.BookForm {
	form := views.BookForm{
		Title:  strings.TrimSpace(c.FormValue("title")),
		Author: strings.TrimSpace(c.FormValue("author")),
		ISBN:   strings.TrimSpace(c.FormValue("isbn")),
		Status: c.FormValue("status"),
		Notes:  strings.TrimSpace(c.FormValue("notes")),
		Cover:  c.FormValue("cover"),
	}

	form.TitleError = checkText(form.Title, "Enter a title")
	form.AuthorError = checkText(form.Author, "Enter an author")

	if isbn := normalizeISBN(form.ISBN); form.ISBN != "" && !validISBN(isbn) {
		form.ISBNError = "This ISBN is not valid. Check it for typos."
	} else {
		form.ISBN = isbn
	}
	if !validStatus(form.Status) {
		form.StatusError = "Choose one of the statuses"
	}
	if _, ok := views.FindCoverColor(form.Cover); !ok {
		form.CoverError = "Choose one of the colors"
	}
	return form
}

func checkText(text, missing string) string {
	switch {
	case text == "":
		return missing
	case utf8.RuneCountInString(text) > maxTextLength:
		return "Use at most 300 characters"
	}
	return ""
}

func validStatus(key string) bool {
	return slices.ContainsFunc(views.Statuses, func(s views.Status) bool { return s.Key == key })
}
