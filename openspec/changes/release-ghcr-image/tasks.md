## 1. Workflow

- [x] 1.1 `release.yml`: the `image` job (after `ci`, `packages: write`, `docker build --pull` of
      `docker/allinone/Dockerfile` with the tag's version, the source label, push of `X.Y.Z` and `latest`).
- [ ] 1.2 Check it on the next tag: the two tags with one digest, the package on the repository.
- [ ] 1.3 Make the package public once (GitHub → package settings), if it was created private.

## 2. Docs

- [x] 2.1 `docs/docker.md`, the create-release skill (check of the package) and CHANGELOG.
