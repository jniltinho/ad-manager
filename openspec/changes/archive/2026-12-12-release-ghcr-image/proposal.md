## Why

The all-in-one image is published to Docker Hub by hand (`make docker-push`), so the repository's **Packages** page
on GitHub is empty and nothing ties an image to the tag it was built from.

## What Changes

- The release workflow gets an `image` job: on a tag `vX.Y.Z`, after the CI, it builds `docker/allinone/Dockerfile`
  and pushes `ghcr.io/jniltinho/ad-manager:X.Y.Z` and `:latest` with the workflow's own token (`packages: write` on
  that job only), labelled with the repository as its source so the package shows on the repository.
- The job is beside the release, not before it: a failed push does not hold the release's files back.
- Docker Hub stays as it is (`make docker-push`, by hand, with every release).

## Out of scope

Pushing to Docker Hub from the workflow (it needs a Docker Hub secret), an image of the server alone (`Dockerfile`),
other architectures, image signing, and removing the Docker Hub image.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `release`: the all-in-one image on GitHub Packages with every tag.

## Impact

`.github/workflows/release.yml`, `docs/docker.md`, `.claude/skills/create-release/SKILL.md`, CHANGELOG. A new
package's visibility on GitHub is private until its owner makes it public once, in the package's settings.
