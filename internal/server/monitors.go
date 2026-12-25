package server

import (
	"database/sql"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/labstack/echo/v5"

	"github.com/Cahllagerfeld/go-htmx/internal/store"
	"github.com/Cahllagerfeld/go-htmx/internal/views"
)

const maxNameLength = 100

func (h *handler) createMonitor(c *echo.Context) error {
	form := parseMonitorForm(c)
	if !form.Valid() {
		return render(c, http.StatusUnprocessableEntity, views.CreateMonitorForm(form))
	}

	m, err := h.queries.CreateMonitor(c.Request().Context(), store.CreateMonitorParams{
		Name:            form.Name,
		URL:             form.URL,
		IntervalSeconds: form.Interval,
	})
	if err != nil {
		return err
	}
	return render(c, http.StatusOK, views.MonitorCreated(m))
}

func (h *handler) showMonitor(c *echo.Context) error {
	m, err := h.findMonitor(c)
	if err != nil {
		return err
	}
	return render(c, http.StatusOK, views.MonitorRow(m))
}

func (h *handler) editMonitor(c *echo.Context) error {
	m, err := h.findMonitor(c)
	if err != nil {
		return err
	}
	return render(c, http.StatusOK, views.EditMonitorRow(m.ID, views.MonitorForm{
		Name:     m.Name,
		URL:      m.URL,
		Interval: m.IntervalSeconds,
	}))
}

func (h *handler) updateMonitor(c *echo.Context) error {
	id, err := echo.PathParam[int64](c, "id")
	if err != nil {
		return err
	}
	form := parseMonitorForm(c)
	if !form.Valid() {
		return render(c, http.StatusUnprocessableEntity, views.EditMonitorRow(id, form))
	}

	m, err := h.queries.UpdateMonitor(c.Request().Context(), store.UpdateMonitorParams{
		ID:              id,
		Name:            form.Name,
		URL:             form.URL,
		IntervalSeconds: form.Interval,
	})
	if err != nil {
		return monitorError(err)
	}
	return render(c, http.StatusOK, views.MonitorRow(m))
}

// deleteMonitor responds with an empty body, which htmx swaps in place of the
// row. Deleting a monitor that is already gone succeeds too.
func (h *handler) deleteMonitor(c *echo.Context) error {
	id, err := echo.PathParam[int64](c, "id")
	if err != nil {
		return err
	}
	if err := h.queries.DeleteMonitor(c.Request().Context(), id); err != nil {
		return err
	}
	// Not 204: htmx skips the swap for that status.
	return c.HTML(http.StatusOK, "")
}

func (h *handler) findMonitor(c *echo.Context) (store.Monitor, error) {
	id, err := echo.PathParam[int64](c, "id")
	if err != nil {
		return store.Monitor{}, err
	}
	m, err := h.queries.GetMonitor(c.Request().Context(), id)
	return m, monitorError(err)
}

func monitorError(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return echo.NewHTTPError(http.StatusNotFound, "This monitor no longer exists")
	}
	return err
}

func parseMonitorForm(c *echo.Context) views.MonitorForm {
	form := views.MonitorForm{
		Name: strings.TrimSpace(c.FormValue("name")),
		URL:  strings.TrimSpace(c.FormValue("url")),
	}

	switch {
	case form.Name == "":
		form.NameError = "Enter a name"
	case utf8.RuneCountInString(form.Name) > maxNameLength:
		form.NameError = "Use at most 100 characters"
	}

	u, err := url.Parse(form.URL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		form.URLError = "Enter a full URL, such as https://example.com"
	}

	// An unparsable interval stays 0, which is not one of the choices.
	form.Interval, _ = strconv.ParseInt(c.FormValue("interval"), 10, 64)
	if !slices.Contains(views.Intervals, form.Interval) {
		form.IntervalError = "Choose one of the intervals"
	}

	return form
}
