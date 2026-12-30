{
  description = "Feature-rich interactive Jira command line (tomsozolins fork)";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixpkgs-unstable";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs =
    {
      self,
      nixpkgs,
      flake-utils,
    }:
    flake-utils.lib.eachDefaultSystem (
      system:
      let
        pkgs = nixpkgs.legacyPackages.${system};

        go = pkgs.go_1_27;
        buildGoModule = pkgs.buildGo127Module;

        version = "1.7.0-unstable-${builtins.substring 0 8 self.lastModifiedDate}";

        jira = (pkgs.jira-cli-go.override { inherit buildGoModule; }).overrideAttrs (_: {
          inherit version;
          src = self // {
            rev = self.rev or self.dirtyRev;
          };
          vendorHash = "sha256-mzZQOZ0y3PWRxiM41XEmuSIkDkxkAnWWr7VXckng8SY=";
          meta = pkgs.jira-cli-go.meta // {
            homepage = "https://github.com/tomsozolins/jira-cli";
            mainProgram = "jira";
          };
        });
      in
      {
        packages = {
          inherit jira;
          default = jira;
        };

        checks.default = jira;

        devShells.default = pkgs.mkShell {
          packages = [
            go
            pkgs.golangci-lint
            pkgs.gnumake
          ];
          shellHook = ''
            export GOTOOLCHAIN=local
            export GOPATH="$PWD/.gopath"
            export GOCACHE="$PWD/.gocache"
            export GOMODCACHE="$PWD/.gopath/pkg/mod"
            export GOLANGCI_LINT_CACHE="$PWD/.golangci-cache"
          '';
        };
      }
    );
}
