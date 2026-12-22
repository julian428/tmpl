{
  description = "Lightweight CLI for creating files from templates with pattern matching and expression evaluation";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
  };

  outputs =
    { self, nixpkgs }:
    let
      systems = [
        "x86_64-linux"
        "aarch64-linux"
        "x86_64-darwin"
        "aarch64-darwin"
      ];
      forAllSystems = nixpkgs.lib.genAttrs systems;
    in
    {
      nixosModules = {
        tmpl = import ./nix/module.nix self;
        default = self.nixosModules.tmpl;
      };

      packages = forAllSystems (
        system:
        let
          pkgs = nixpkgs.legacyPackages.${system};
        in
        {
          tmpl = pkgs.buildGoModule (finalAttrs: {
            pname = "tmpl";
            version = "0.3.1";
            src = ./.;
            vendorHash = null;

            ldflags = [
              "-s"
              "-w"
            ];

            meta = {
              description = "Lightweight CLI for creating files from templates with pattern matching and expression evaluation";
              homepage = "https://github.com/julian428/tmpl";
              changelog = "https://github.com/julian428/tmpl/releases/tag/v${finalAttrs.version}";
              license = pkgs.lib.licenses.mit;
              mainProgram = "tmpl";
            };
          });

          default = self.packages.${system}.tmpl;
        }
      );

      devShells = forAllSystems (
        system:
        let
          pkgs = nixpkgs.legacyPackages.${system};
        in
        {
          default = pkgs.mkShell {
            packages = with pkgs; [
              go
              delve
              gdlv
              golangci-lint
            ];
          };
        }
      );
    };
}
