# go-htmx-first-steps

A bookshelf for your books at home, built with Go, [Echo](https://echo.labstack.com),
[templ](https://templ.guide), [htmx](https://htmx.org),
[Tailwind CSS](https://tailwindcss.com) and SQLite.

## Development

Requires [devenv](https://devenv.sh).

Open a shell with `devenv shell`. It provides these commands:

| Command    | What it does                                                     |
| ---------- | ---------------------------------------------------------------- |
| `dev`      | Starts the app with live reload at http://localhost:7332         |
| `generate` | Rebuilds the generated code                                      |
| `check`    | Checks the generated code and formatting, and runs the tests     |
| `build`    | Builds a single self-contained binary, `bin/go-htmx-first-steps` |

The generated files (`*_templ.go`, `static/app.css` and the sqlc code) are
committed. `dev` rebuilds the templates and CSS for you. Without it, run
`generate` after editing a `.templ` file, `styles/app.css` or the SQL.

Run `generate` before committing, too: while `dev` is running, Tailwind keeps
classes you have since removed in `static/app.css`. `check` tells you if you
forgot.

The server listens on `localhost:8080`; set `ADDR` to change it. Data is stored
in `books.db` in the working directory; set `DB_PATH` to change it.

## Database

Queries are written in SQL and turned into Go by [sqlc](https://sqlc.dev). Run
`generate` after editing `internal/store/queries.sql` or adding a file to
`internal/store/migrations`. Migrations run when the server starts.

## Layout

- `main.go`: entry point, embeds `static/`
- `devenv.nix`: development tools; its commands are in `nix`
- `internal/server`: routes and handlers
- `internal/store`: SQLite access and migrations
- `internal/views`: templ components
- `styles`: Tailwind input
- `static`: compiled CSS, a little JavaScript, fonts and the vendored htmx 4.0.2
