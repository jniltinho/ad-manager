## 1. Echo v5.5.0

- [x] 1.1 `go get github.com/labstack/echo/v5@v5.5.0 && go mod tidy` (root module).
- [x] 1.2 Read the v5.5.0 behavior changes against the code (`Stream`, `StartTLS`, `JSONP`, CSRF, binding of
      embedded pointers, `Router.Remove`); `go vet ./...` and `go test ./...`, including `TestOpenAPICoversRoutes`.
- [x] 1.3 `internal/server`: a test of `agentBackupDownload` with a fake agent that closes the connection before the
      first byte after `Content-Length: 100` (a 5xx), one that answers `Content-Length: 0` (`200`, empty) and one that
      sends the archive (`200`, headers passed on); the first case fails on v5.4.7.
- [x] 1.4 `internal/server`: a login with `Content-Type: Application/JSON` answers `200`.

## 2. Go

- [x] 2.1 Confirm 1.27.5 is still the newest Go at go.dev/dl when applying; if a newer patch is out, move
      `go.mod`, `desktop/go.mod` and `GO_VERSION`/`GO_SHA256` of `desktop/docker/Dockerfile` together
      (`scripts/toolchain-versions.sh`).

## 3. Docs, build and review

- [x] 3.1 CHANGELOG (no doc names the Echo patch version).
- [x] 3.2 `make check && make test`, `make samba-up && make test-integration`, `make desktop-check`, `make build`.
- [x] 3.3 Review with Codex (`codex exec --sandbox read-only`).
