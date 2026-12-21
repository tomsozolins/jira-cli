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

        # TODO: Remove this override when nixpkgs-unstable has go_1_27 1.27.5 (go.mod needs it).
        go = pkgs.go_1_27.overrideAttrs (_: {
          version = "1.27.5";
          src = pkgs.fetchurl {
            url = "https://go.dev/dl/go1.27.5.src.tar.gz";
            hash = "sha256-cri6xmlmaxpycG8HA7q/iTbzFhg6/UzcR5rbKlmzR3k=";
          };
        });
        buildGoModule = pkgs.buildGoModule.override { inherit go; };

        version = "1.7.0-unstable-${builtins.substring 0 8 self.lastModifiedDate}";

        jira = (pkgs.jira-cli-go.override { inherit buildGoModule; }).overrideAttrs (_: {
          inherit version;
          src = self // {
            rev = self.rev or self.dirtyRev;
          };
          vendorHash = "sha256-yjbqzQIjvpl+K/lfimr9gBt17r+Z2C2MkaAChqrZruU=";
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
            (pkgs.golangci-lint.override { buildGo127Module = buildGoModule; })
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
