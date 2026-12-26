{ pkgs, ... }:

{
  # One file per command.
  imports = [
    ./nix/build.nix
    ./nix/check.nix
    ./nix/dev.nix
    ./nix/generate.nix
  ];

  packages = [
    pkgs.git
    pkgs.sqlc
    pkgs.tailwindcss_4
    pkgs.templ
  ];

  # https://devenv.sh/languages/
  languages.go.enable = true;
}
