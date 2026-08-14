{
  description = "CyberArk to 1Password sync helper";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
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

        version = self.shortRev or "dirty";
      in
      {
        packages = rec {
          default = capa;

          capa = pkgs.buildGoModule {
            pname = "capa";
            inherit version;
            src = self;

            vendorHash = "sha256-6HukTP9G2Ynmij891sk2YBXJGo2wrK0OAe897kvt3Dk=";

            ldflags = [
              "-s"
              "-w"
              "-X github.com/sorend/capa/cmd.version=${version}"
            ];

            meta = with pkgs.lib; {
              description = "Sync daily passwords from CyberArk into a 1Password vault";
              longDescription = ''
                Small Go CLI to sync passwords from CyberArk into 1Password.
                Passwords are entered via a terminal prompt.
              '';
              homepage = "https://github.com/sorend/capa";
              mainProgram = "capa";
            };
          };
        };

        devShells.default = pkgs.mkShell {
          buildInputs = with pkgs; [
            go
            gopls
            gotools
          ];
        };
      }
    );
}
