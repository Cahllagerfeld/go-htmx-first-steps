{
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
