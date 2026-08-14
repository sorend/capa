
# CyberArk to pass sync helper

Small Go CLI to sync passwords from CyberArk into `pass` -- can use it daily :-)

## Installation

### Nix

This repository is a Nix flake. You can build and run it directly from the repo:

```bash
nix run github:sorend/capa
```

or install it into your NixOS/Home Manager configuration:

```nix
{
  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixos-unstable";
    capa = {
      url = "github:sorend/capa";
      inputs.nixpkgs.follows = "nixpkgs";
    };
  };

  outputs = { nixpkgs, capa, ... }: {
    nixosConfigurations.myhost = nixpkgs.lib.nixosSystem {
      modules = [
        ({ pkgs, ... }: {
          environment.systemPackages = [ capa.packages.${pkgs.system}.default ];
        })
      ];
    };
  };
}
```

> **Note:** because the repo is private, the `git+ssh://` URL must be used instead of `github:sorend/capa` (the `github:` scheme needs an auth token, `git+ssh://` uses your SSH key). The package is also available as `nix build .#capa` inside the repo, and `nix develop` drops you into a shell with Go tooling.

### Binary

Download the latest binary from the [GitHub Releases](https://github.com/sorend/capa/releases) page.

Installation means putting the binary somewhere in your PATH, for example `/usr/local/bin/` on Linux.

## Usage

Command-summary:

- `capa sync` -- fetches current passwords from CyberArk PAM and stores them in the `pass` store under `cyberark/<domain>/<user>`

For full commandline options can be seen using `capa --help`

## Example usage

Sync passwords

```bash
$ capa sync
```

You will be prompted for AD password and will have to approve the login on your phone. Passwords will be put into the `pass` store under `cyberark/<domain>/<user>`.  If you want to
use a different prefix, you can do like:

```bash
$ capa sync --prefix MyCyberArk
```

The CyberArk vault is specified with `-u/--url`, and a custom CA certificate for it (e.g. a corporate CA) with `--cacert`:

```bash
$ capa sync --url https://pam.example.com/PasswordVault/API --cacert /path/to/ca.pem
```

If you have some users in CyberArk which are not relevant anymore, you can delete the prefix in `pass`, and it will be re-created. You can reset the `cyberark` prefix with `pass`:

```bash
$ pass rm -r cyberark
```

### Headless mode?

Passwords are always entered via a terminal prompt, so the tool works fine on headless systems.

## Support?

Nope :-)   You can write to me on Slack, but it's not sure I can resolve your problem. If it does not work, you can always fall-back to how you used to use CyberArk.

## Links:

* [CyberArk REST API documentation](https://docs.cyberark.com/Product-Doc/OnlineHelp/PAS/Latest/en/Content/WebServices/Implementing%20Privileged%20Account%20Security%20Web%20Services%20.htm)


## Development

The CLI is written in Go. You need to install the latest Go.

Building is done using [Makefile](./Makefile):

```bash
> make
Usage:
build                          Build Linux and Mac binaries
clean                          Clean build artifacts
install                        Install the Linux version locally
```
