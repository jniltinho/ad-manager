## 1. Go 1.27.5

- [x] 1.1 `go.mod` and `desktop/go.mod`: `go 1.27.5`; `desktop/docker/Dockerfile`: `GO_VERSION=1.27.5` and
      `GO_SHA256=174b28eaedab04ef98bf14ee72d24122d14f66fcde618c76028b61d9f88fff91` (`go1.27.5.linux-amd64.tar.gz`
      at go.dev/dl; check it again when applying). The host's Go is 1.27.4: upgrade it or let `GOTOOLCHAIN=auto`
      download 1.27.5.
- [x] 1.2 `go vet ./...` and `go test ./...` in both modules; fix what the new toolchain reports.

## 2. Echo v5.4.7

- [x] 2.1 `go get github.com/labstack/echo/v5@v5.4.7 && go mod tidy` (root module).
- [x] 2.2 Read the v5.4.3–v5.4.7 release notes against `internal/server` (router path validation, `RealIP` behind
      `trust_proxy`, the SPA handler, the agent and asynqmon routes); `go test ./internal/server/...`, including
      `TestOpenAPICoversRoutes`.
- [x] 2.3 `internal/server`: a test of `param()` (`server.go`: Echo hands over the raw segment and the helper
      unescapes it once) through the router — a login with an encoded space or `%2F` reaches the handler decoded
      once, a doubly encoded value (`%252F`) stays `%2F`, and a dot segment never reaches another route.
- [x] 2.4 Smoke test on the Docker Samba: sign in, a path with an encoded segment (`/api/users/%2e%2e/…`) answers
      404 or 400, never another route; the audit log keeps the client address behind `trust_proxy`.

## 3. vite-plus 1.10.0

- [x] 3.1 `frontend/package.json`: `vite-plus` `1.10.0`, overrides `vite` →
      `npm:@voidzero-dev/vite-plus-core@8.4.2000` and `vitest` → `5.1.2`; `npm install`, commit `package-lock.json`.
- [x] 3.2 `npm run check` (oxfmt, oxlint), `npm test`, `npm run build` and `npm run build:desktop`; fix the findings
      without disabling rules.
- [x] 3.3 Visual comparison as `scripts/visual-ci.sh` does (the base commit with the old toolchain builds the
      baseline, the upgraded build is compared): 5 tests, every theme, no pixel differs.

## 4. One version in every place

- [x] 4.1 `scripts/toolchain-versions.sh`: compare the Go version of the three files, and `frontend/package.json`'s
      overrides with `node_modules/vite-plus/package.json`'s `vite` and `vitest`; a message naming files and versions.
- [x] 4.2 Run it from `make check` and from `.github/workflows/ci.yml` (after `npm ci`).
- [x] 4.3 Try the two failing scenarios by hand (one stale `GO_VERSION`, one stale override).

## 5. Docs, build and review

- [x] 5.1 `docs/development.md` (Go 1.27.5+, vite-plus 1.10), `docs/smb-go-study.md`, CHANGELOG.
- [x] 5.2 `make check && make test`, `make samba-up && make test-integration`, `make desktop-check`, `make build`.
- [x] 5.3 `docker build` of the server and all-in-one images (Go and Node stages) and of the desktop toolchain image
      (`make desktop-check`: the new `GO_SHA256`).
- [x] 5.4 Review with Codex (`codex exec --sandbox read-only`).

## 6. Found while applying

- [x] 6.1 `param()`: unescape only when the request has a `URL.RawPath` (a doubly encoded value was decoded twice).
- [x] 6.2 `Makefile`: `docker build --pull` (a cached `golang:1.27-alpine` on 1.27.3 fails with `GOTOOLCHAIN=local`);
      gofmt skips `.claude/` (session worktrees).
- [x] 6.3 `themes.spec.mjs`: fixture for `GET /api/settings/config` (missing since v0.30.0) and the toast held in
      the `groups-new-invalid` shot.
