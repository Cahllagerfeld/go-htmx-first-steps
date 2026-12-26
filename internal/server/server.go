// Package server wires up the HTTP routes and handlers.
package server

import (
	"io/fs"
	"net/http"

	"github.com/a-h/templ"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	"github.com/Cahllagerfeld/go-htmx-first-steps/internal/store"
)

type handler struct {
	queries *store.Queries
}

// New returns an Echo instance with all routes registered. Files in static are
// served under /static.
func New(static fs.FS, queries *store.Queries) *echo.Echo {
	h := &handler{queries: queries}

	e := echo.New()
	e.HTTPErrorHandler = handleError
	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())
	// Stops other websites from submitting forms to this server.
	e.Use(echo.WrapMiddleware(http.NewCrossOriginProtection().Handler))

	e.StaticFS("/static", static)
	e.GET("/", h.home)
	e.GET("/cover", h.previewCover)

	e.GET("/books/new", h.newBook)
	e.POST("/books", h.createBook)
	e.GET("/books/:id/edit", h.editBook)
	e.PUT("/books/:id", h.updateBook)
	e.PATCH("/books/:id/status", h.updateBookStatus)
	e.DELETE("/books/:id", h.deleteBook)

	return e
}

// render buffers the component so that a failed render produces a clean error
// response instead of a half-written page.
func render(c *echo.Context, status int, component templ.Component) error {
	buf := templ.GetBuffer()
	defer templ.ReleaseBuffer(buf)

	if err := component.Render(c.Request().Context(), buf); err != nil {
		return err
	}
	return c.HTMLBlob(status, buf.Bytes())
}
