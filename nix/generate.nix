{
  # Regenerates all generated code: queries, templates and CSS.
  scripts.generate.exec = ''
    set -e
    cd "$DEVENV_ROOT"
    sqlc generate
    templ generate
    tailwindcss --input styles/app.css --output static/app.css --minify
  '';
}
