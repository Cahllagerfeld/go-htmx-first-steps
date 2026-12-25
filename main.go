package main

import (
	"cmp"
	"context"
	"embed"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/labstack/echo/v5"

	"github.com/Cahllagerfeld/go-htmx/internal/server"
)

//go:embed static
var staticFiles embed.FS

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	e := server.New(echo.MustSubFS(staticFiles, "static"))

	sc := echo.StartConfig{
		Address:    cmp.Or(os.Getenv("ADDR"), "localhost:8080"),
		HideBanner: true,
	}
	if err := sc.Start(ctx, e); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}
