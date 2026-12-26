{
  # Verifies everything without changing any files.
  scripts.check.exec = ''
    set -e
    cd "$DEVENV_ROOT"

    outdated() {
      echo "$1 is out of date. Run 'generate' to update it." >&2
      exit 1
    }
    sqlc diff || outdated "The sqlc code"
    templ generate --check || outdated "The templ code"
    css=$(mktemp)
    trap 'rm -f "$css"' EXIT
    tailwindcss --input styles/app.css --output "$css" --minify
    cmp "$css" static/app.css || outdated "static/app.css"

    unformatted=$(gofmt -l main.go internal)
    if [ -n "$unformatted" ]; then
      echo "Not formatted with gofmt:" >&2
      echo "$unformatted" >&2
      exit 1
    fi
    go vet ./...
    go test ./...
    echo "All checks passed."
  '';
}
