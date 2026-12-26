package views

import (
	"fmt"
	"net/url"

	"github.com/Cahllagerfeld/go-htmx-first-steps/internal/store"
)

// A Status says where a book is on its way to being read.
type Status struct {
	Key   string
	Label string
}

var Statuses = []Status{
	{"want", "Want to read"},
	{"reading", "Reading"},
	{"read", "Read"},
}

// Shelf is the visible part of the library.
type Shelf struct {
	Books  []store.Book
	Filter Filter
	// Counts has the number of books matching the query per status, and in
	// total under the empty key.
	Counts map[string]int
}

// Filter selects books. Empty fields match everything.
type Filter struct {
	Query  string
	Status string
}

// URL returns the address of the shelf with this filter applied.
func (f Filter) URL() string {
	params := url.Values{}
	if f.Query != "" {
		params.Set("q", f.Query)
	}
	if f.Status != "" {
		params.Set("status", f.Status)
	}
	if len(params) == 0 {
		return "/"
	}
	return "/?" + params.Encode()
}

func (f Filter) withStatus(status string) Filter {
	f.Status = status
	return f
}

// BookForm holds submitted values and their validation errors, so that a
// rejected form can be shown again as the user left it. ID is 0 for a book
// that has not been saved yet.
type BookForm struct {
	ID     int64
	Title  string
	Author string
	ISBN   string
	Status string
	Notes  string
	Cover  string

	TitleError  string
	AuthorError string
	ISBNError   string
	StatusError string
	CoverError  string
}

func (f BookForm) Valid() bool {
	return f.TitleError == "" && f.AuthorError == "" && f.ISBNError == "" && f.StatusError == "" && f.CoverError == ""
}

func bookPath(id int64) string {
	return fmt.Sprintf("/books/%d", id)
}

// Naming every book makes it glide to its new place, but browsers get slow
// when many elements are animated at once.
const maxAnimatedBooks = 60

func transitionStyle(id int64, visible int) map[string]string {
	if visible > maxAnimatedBooks {
		return nil
	}
	return map[string]string{"view-transition-name": fmt.Sprintf("book-%d", id)}
}
