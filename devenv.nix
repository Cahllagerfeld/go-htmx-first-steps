{ pkgs, ... }:

{
  packages = [
    pkgs.git
    pkgs.sqlc
    pkgs.tailwindcss_4
    pkgs.templ
  ];

  # https://devenv.sh/languages/
  languages.go.enable = true;

  # Regenerates all generated code: queries, templates and CSS.
  scripts.generate.exec = ''
    set -e
    cd "$DEVENV_ROOT"
    sqlc generate
    templ generate
    tailwindcss --input styles/app.css --output static/app.css --minify
  '';

  # Rebuilds templates and CSS, restarts the server and reloads the browser on
  # change.
  scripts.dev.exec = ''
    cd "$DEVENV_ROOT"
    trap 'kill $(jobs -p) 2>/dev/null; wait' EXIT
    trap 'exit 130' INT
    trap 'exit 143' TERM

    # "always" keeps Tailwind watching when stdin is closed.
    tailwindcss --input styles/app.css --output static/app.css --minify --watch=always &
    templ generate --watch \
      --watch-pattern='\.(go|templ|js)$|static/app\.css$' \
      --proxy="http://localhost:8080" \
      --proxyport=7332 \
      --open-browser=false \
      --cmd="go run ." &
    wait -n
  '';
}
