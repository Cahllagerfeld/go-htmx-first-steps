# go-htmx

A self-hosted uptime monitor built with Go, [Echo](https://echo.labstack.com),
[templ](https://templ.guide) and [htmx](https://htmx.org).

## Development

Requires [devenv](https://devenv.sh).

```sh
devenv shell
dev            # live reload at http://localhost:7332
go test ./...
```

`dev` regenerates the templates for you. Without it, run `templ generate` after
editing a `.templ` file. The generated `*_templ.go` files are committed.

To build a single self-contained binary:

```sh
templ generate && go build -o bin/go-htmx .
```

The server listens on `localhost:8080`; set `ADDR` to change it.

## Layout

- `main.go`: entry point, embeds `static/`
- `internal/server`: routes and handlers
- `internal/views`: templ components
- `static`: CSS and the vendored htmx 4.0.2
