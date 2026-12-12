## Why

Echo v5.5.0 (2026-12-12) is out with fixes the panel and the agent run through: `Context.Stream` sent its status
before the first chunk, so a backup or quarantine download whose source fails before its first byte answered an empty
`200 OK` — the browser saved a zero-byte "backup" as a success. It also fixes a stack overflow in `Response.Flush`
from a `Before` callback (since v5.4.7), case-insensitive `Content-Type` in `BindBody`, `SetRequest` keeping stale
query parameters, a pooled context keeping strings of earlier paths, and a panic when binding into an embedded
pointer.

Go stays on **1.27.5**: it is the newest release (go.dev/dl, 2026-12-12; there is no 1.27.6 nor 1.28). The
toolchain check (`scripts/toolchain-versions.sh`) already holds the three build files on it.

## What Changes

- **Echo v5.5.0**: `go get github.com/labstack/echo/v5@v5.5.0 && go mod tidy` in the root module (the desktop
  module does not import Echo). No new public API, dependency or minimum Go version.
- **Behavior changes of v5.5.0 read against the code**:
  - `Stream`: used by the backup downloads (panel and agent) and the quarantine file download. The readers never
    flush `c.Response()`, so they keep their status; a read error before the first chunk now reaches the error
    handler as a 5xx (`Content-Length` incomplete, connection dropped). An answer empty by its own framing — an
    empty quarantined file — still passes as `200`.
  - `BindBody` matches the media type case-insensitively: `c.Bind` reads the panel's login
    (`internal/server/server.go`) and the agent's backup start (`internal/agent/backup.go`); a
    `Content-Type: Application/JSON` is now accepted there instead of rejected. The other handlers decode JSON
    themselves.
  - `StartTLS`/`StartConfig`, `JSONP`, a custom `JSONSerializer`, CSRF, CORS, Rewrite, Decompress, BodyDump,
    `Router.Remove`/`RouteNotFound` and `AutoHandleHEAD`: not used (the servers are `net/http` servers with Echo as
    the handler).
  - Binding of embedded pointers: no bound struct embeds a pointer.
- **Tests**: an agent that drops the connection before the first byte of a backup makes the panel's download answer
  a 5xx, never `200` (fails on v5.4.7, passes on v5.5.0); an empty file still answers `200`; a login with
  `Content-Type: Application/JSON` succeeds.

## Out of scope

Other Go modules (`go get -u` of everything), npm packages, Go 1.28, `third_party/`, the archived desktop apps.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `backup-samba`: a download that fails before its first byte is an error, not an empty success.
- `web-panel`: a JSON body's media type in any letter case.

## Impact

`go.mod`, `go.sum`, a test in `internal/server`, `docs/development.md` (Echo version, if named), CHANGELOG. The
release after it rebuilds every package with Echo v5.5.0; the API (`openapi.yaml`) does not change.
