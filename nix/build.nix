{
  # Builds a single self-contained binary.
  scripts.build.exec = ''
    set -e
    cd "$DEVENV_ROOT"
    generate
    go build -o bin/go-htmx-first-steps .
    echo "Built bin/go-htmx-first-steps"
  '';
}
