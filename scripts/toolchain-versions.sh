#!/usr/bin/env bash
# Fails when a toolchain version named in more than one build file differs: the Go patch version, and the vite and
# vitest overrides against the installed vite-plus. Run by `make check` and by CI, after `npm ci` in frontend/.
set -euo pipefail
cd "$(dirname "$0")/.."
fail=0
root=$(sed -n 's/^go //p' go.mod)
desktop=$(sed -n 's/^go //p' desktop/go.mod)
image=$(sed -n 's/^ARG GO_VERSION=//p' desktop/docker/Dockerfile)
if [[ -z "$root" || "$root" != "$desktop" || "$root" != "$image" ]]; then
  echo "Go version differs: go.mod $root, desktop/go.mod $desktop, desktop/docker/Dockerfile GO_VERSION $image" >&2
  fail=1
fi
node -e '
const overrides = require("./frontend/package.json").overrides
const plus = require("./frontend/node_modules/vite-plus/package.json")
let bad = 0
for (const name of ["vite", "vitest"]) {
  if (overrides[name] === plus.dependencies[name]) continue
  console.error(`frontend/package.json overrides.${name} is ${overrides[name]}, vite-plus ${plus.version} depends on ${plus.dependencies[name]}`)
  bad = 1
}
process.exit(bad)' || fail=1
exit $fail
