{ pkgs, ... }:

{
  packages = [
    pkgs.git
    pkgs.templ
  ];

  # https://devenv.sh/languages/
  languages.go.enable = true;

  # Regenerates templates, restarts the server and reloads the browser on change.
  scripts.dev.exec = ''
    cd "$DEVENV_ROOT"
    exec templ generate --watch \
      --watch-pattern='\.(go|templ|css|js)$' \
      --proxy="http://localhost:8080" \
      --proxyport=7332 \
      --open-browser=false \
      --cmd="go run ."
  '';
}
