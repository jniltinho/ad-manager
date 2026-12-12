# packaging Specification

## Purpose
How the packages manage their services on install and upgrade.

## Requirements

### Requirement: Services on install and upgrade
The `.deb` SHALL NOT enable or start any service on a fresh install, and on an upgrade SHALL restart only the panel
and agent services that are running, so they run the new binary, reporting which ones it restarted.

#### Scenario: Upgrade with the services running
- **WHEN** the operator installs a newer `.deb` while `ad-manager` and `ad-manager-agent` are active
- **THEN** both are restarted by the package and `/api/health` reports the new version

#### Scenario: Upgrade with a service stopped
- **WHEN** the operator upgrades a machine where `ad-manager-agent` is stopped or disabled
- **THEN** the package leaves it stopped and does not enable it

#### Scenario: Fresh install
- **WHEN** the package is installed for the first time
- **THEN** no service is started or enabled

### Requirement: One toolchain version
The build files SHALL name one Go patch version — the `go` line of `go.mod` and of `desktop/go.mod` and `GO_VERSION`
in `desktop/docker/Dockerfile` — and the `vite` and `vitest` overrides of `frontend/package.json` SHALL be the
versions the installed `vite-plus` depends on. `make check` and CI MUST fail when they differ.

#### Scenario: Versions agree
- **WHEN** `make check` runs with Go 1.27.5 in the three files and the overrides of vite-plus 1.10.0
- **THEN** it passes

#### Scenario: A Go version left behind
- **WHEN** `go.mod` says `go 1.27.5` and `desktop/docker/Dockerfile` still has `GO_VERSION=1.27.3`
- **THEN** `make check` fails naming the two files and versions

#### Scenario: An override left behind
- **WHEN** `vite-plus` is upgraded and the `vite` override still names the old `@voidzero-dev/vite-plus-core`
- **THEN** `make check` fails naming the override and the version vite-plus depends on
