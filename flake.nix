{
  description = "Advent of Code 2026 in Go";

  inputs.nixpkgs.url = "github:NixOS/nixpkgs/nixpkgs-unstable";

  outputs =
    { nixpkgs, ... }:
    let
      systems = [ "aarch64-darwin" "x86_64-linux" "aarch64-linux" ];
      forAllSystems = f: nixpkgs.lib.genAttrs systems (system: f nixpkgs.legacyPackages.${system});
    in
    {
      devShells = forAllSystems (pkgs: {
        # go.mod asks for Go 1.27.3.
        default = pkgs.mkShell {
          packages = with pkgs; [
            go
          ];
        };
      });
    };
}
