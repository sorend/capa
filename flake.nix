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
          default = ca1p;

          ca1p = pkgs.buildGoModule {
            pname = "ca1p";
            inherit version;
            src = self;

            vendorHash = "sha256-KNFE4tEpBtVTMn+0sVLlKYu9IyUORFeYZH+c3cVobns=";

            ldflags = [
              "-s"
              "-w"
              "-X github.com/sorend/ca1p/cmd.version=${version}"
            ];

            meta = with pkgs.lib; {
              description = "Sync daily passwords from CyberArk into a 1Password vault";
              longDescription = ''
                Small Go CLI to sync passwords from CyberArk into 1Password.
                Passwords are entered via a terminal prompt.
              '';
              homepage = "https://github.com/sorend/ca1p";
              mainProgram = "ca1p";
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
