package server

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/labstack/echo/v5"

	"github.com/Cahllagerfeld/go-htmx-first-steps/internal/views"
)

// handleError renders errors as HTML. htmx 4 swaps error responses into the
// page like any other, so for htmx requests the message is redirected to the
// #flash area instead of replacing whatever the request was targeting.
func handleError(c *echo.Context, err error) {
	if r, _ := echo.UnwrapResponse(c.Response()); r != nil && r.Committed {
		return
	}

	status := http.StatusInternalServerError
	var sc echo.HTTPStatusCoder
	if errors.As(err, &sc) && sc.StatusCode() != 0 {
		status = sc.StatusCode()
	}
	message := http.StatusText(status)
	if he, ok := errors.AsType[*echo.HTTPError](err); ok && he.Message != "" {
		message = he.Message
	}

	component := views.ErrorPage(message)
	if c.Request().Header.Get("HX-Request") == "true" {
		c.Response().Header().Set("HX-Retarget", "#flash")
		c.Response().Header().Set("HX-Reswap", "innerHTML")
		component = views.ErrorMessage(message)
	}
	if err := render(c, status, component); err != nil {
		slog.Error("render error response", "error", err)
	}
}
