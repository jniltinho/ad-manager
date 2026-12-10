## Why

The toolchain is behind security releases published since v0.30.0:

- **Go 1.27.3 → 1.27.5**: 1.27.4 (2026-11-10) has security fixes to the go command, the compiler, the linker, cgo
  and `net/http`; 1.27.5 (2026-12-08) to `encoding/json`, `mime`, `mime/multipart` and `net/http` — the packages
  behind every request the panel and the agent parse.
- **Echo v5.4.2 → v5.4.7**: five releases with advisories (static route-guard bypass GHSA-v97q-3xf5-rj74, proxy
  identity headers GHSA-h6x5-phvw-c55c, redirect open redirect GHSA-3f6j-cw5h-qw9c, proxy dot segments
  GHSA-w5j2-g3fc-pwr6). The panel uses none of the Proxy, Rewrite or Redirect middleware and no `Static` route (the
  SPA is served by its own handler), so no advisory is known to be reachable — the upgrade keeps it that way and
  takes the router's path validation.
- **vite-plus 1.3.0 → 1.10.0**: seven minor releases of the frontend toolchain (Vite, Vitest 5.0.5 → 5.1.2, oxlint
  1.88 → 1.97, oxfmt 0.73 → 0.82). Its core package changed its version line: `@voidzero-dev/vite-plus-core` is now
  `8.4.2000`, so the `vite` override in `package.json`, pinned to `1.3.0`, must move with it.

The versions also live in more than one place (`go.mod`, `desktop/go.mod`, `GO_VERSION` in
`desktop/docker/Dockerfile`; `vite-plus` and two `overrides` in `frontend/package.json`) with nothing checking that
they agree.

## What Changes

- **Go 1.27.5**: the `go` line of `go.mod` and `desktop/go.mod`, and `GO_VERSION` with its `GO_SHA256` in
  `desktop/docker/Dockerfile` (the archive is checked against it). CI reads the version from the two `go.mod`
  (`go-version-file`). The server and all-in-one images build on the floating `golang:1.27-alpine` tag: they take
  the newest 1.27 patch of the day they are built, and the `go` line makes 1.27.5 their floor. A host with an older
  Go (1.27.4 here) downloads 1.27.5 through `GOTOOLCHAIN=auto`, or needs the upgrade. `docs/development.md` and
  `docs/smb-go-study.md` name the version.
- **Echo v5.4.7**: `go get github.com/labstack/echo/v5@v5.4.7 && go mod tidy` in the root module (the desktop module
  does not import Echo). No source change is expected: the API is the same within v5.4.
- **vite-plus 1.10.0**: `vite-plus` pinned to `1.10.0` (no caret, like its overrides), the overrides
  `vite: npm:@voidzero-dev/vite-plus-core@8.4.2000` and `vitest: 5.1.2`, a regenerated `package-lock.json`. Node
  stays 24 (vite-plus 1.10 wants `^24.11`; CI and the Docker images use the latest 24). New oxlint findings and oxfmt
  reformatting are fixed in the same change, without disabling rules.
- **One version in every place**: a script, run by `make check` and by CI (`ci.yml` does not call `make check`),
  fails when the Go version of `go.mod`, `desktop/go.mod` and `desktop/docker/Dockerfile` differ, or when
  `vite-plus`'s own `vite` and `vitest` versions differ from the `overrides` in `frontend/package.json`.
- **Found while applying it**:
  - `param()` (`internal/server`) unescaped every path parameter, but Echo hands over the raw segment only when the
    request has a `URL.RawPath`; otherwise the parameter is already decoded, and a doubly encoded value (`%252F`)
    was decoded twice. It now unescapes only with a `RawPath` (the same on v5.4.2 and v5.4.7).
  - The official `golang` images set `GOTOOLCHAIN=local`: a cached `golang:1.27-alpine` older than `go.mod`'s `go`
    line fails the build, so `make docker-build` and `make docker-allinone` pass `--pull`.
  - `make check` ran gofmt over the session worktrees in `.claude/`; they are skipped.
  - The visual test was broken since v0.30.0 (no fixture for `GET /api/settings/config`) and its
    `groups-new-invalid` shot raced the toast's 4 s timer; both fixed in `themes.spec.mjs`.
- **Adjustments the upgrade asks for**: whatever `go vet`, the Go tests, `vp check`, `vp test` and the visual
  comparison report after the upgrade (`scripts/visual-ci.sh` builds the base commit for the baseline, then compares
  the upgraded build: a pixel difference is explained before it is accepted).

## Out of scope

The other Go modules and npm packages (a `go get -u` or `npm update` of everything), Go 1.28, Echo v6, Node 26,
Tailwind, Vue, Wails, `third_party/` (upstream code as is, its own `go.mod`), the archived desktop apps, and
`govulncheck` in CI (a later change).

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `packaging`: one toolchain version across the build files, checked by `make check`.

## Impact

`go.mod`, `go.sum`, `desktop/go.mod`, `desktop/go.sum`, `desktop/docker/Dockerfile`, `frontend/package.json`,
`frontend/package-lock.json`, `scripts/toolchain-versions.sh` (new), `Makefile` (`check`), `.github/workflows/ci.yml`,
`internal/server` (a test of encoded path parameters), `docs/development.md`, `docs/smb-go-study.md`, CHANGELOG; source
files only where the new linter, formatter or vet ask. The release after it rebuilds every package (server, agent,
`.deb`, desktop for Linux, Windows and macOS) with Go 1.27.5, and the Docker images with 1.27.5 or a later 1.27
patch.
