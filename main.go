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

	"github.com/Cahllagerfeld/go-htmx-first-steps/internal/server"
	"github.com/Cahllagerfeld/go-htmx-first-steps/internal/store"
)

//go:embed static
var staticFiles embed.FS

func main() {
	if err := run(); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := store.Open(ctx, cmp.Or(os.Getenv("DB_PATH"), "books.db"))
	if err != nil {
		return err
	}
	defer db.Close()

	e := server.New(echo.MustSubFS(staticFiles, "static"), store.New(db))

	sc := echo.StartConfig{
		Address:    cmp.Or(os.Getenv("ADDR"), "localhost:8080"),
		HideBanner: true,
	}
	return sc.Start(ctx, e)
}
