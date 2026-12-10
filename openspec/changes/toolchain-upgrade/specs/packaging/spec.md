## ADDED Requirements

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
