// Package server wires up the HTTP routes and handlers.
package server

import (
	"io/fs"
	"net/http"
	"time"

	"github.com/a-h/templ"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	"github.com/Cahllagerfeld/go-htmx/internal/views"
)

type handler struct {
	startedAt time.Time
}

// New returns an Echo instance with all routes registered. Files in static are
// served under /static.
func New(static fs.FS) *echo.Echo {
	h := &handler{startedAt: time.Now()}

	e := echo.New()
	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())

	e.StaticFS("/static", static)
	e.GET("/", h.home)
	e.GET("/uptime", h.uptime)

	return e
}

func (h *handler) home(c *echo.Context) error {
	return render(c, http.StatusOK, views.Home(time.Since(h.startedAt)))
}

// uptime returns only the uptime fragment, which htmx swaps into the page.
func (h *handler) uptime(c *echo.Context) error {
	return render(c, http.StatusOK, views.Uptime(time.Since(h.startedAt)))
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
