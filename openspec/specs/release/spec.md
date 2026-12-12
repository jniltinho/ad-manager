# release Specification

## Purpose
One release for the server and the desktop app, built and checked by one CI.

## Requirements

### Requirement: One release for the server and the desktop app
A tag `vX.Y.Z` SHALL publish one release with the server's packages and the desktop app's (a Linux AppImage and the bare
binary's `.tar.gz`, Windows, macOS universal) and one `checksums.txt`, after the CI of both passed; the desktop app SHALL carry
the tag's version X.Y.Z, given to its build.

#### Scenario: Release with both
- **WHEN** the tag `v0.27.0` is pushed
- **THEN** the release `v0.27.0` has `ad-manager_v0.27.0_linux_amd64.tar.gz`, `ad-manager_0.27.0_amd64.deb`,
  `ad-manager-desktop_0.27.0_{linux_x86_64.AppImage,linux_x86_64.tar.gz,windows_x86_64.zip,macos_universal.zip}`
  and `checksums.txt`, and no desktop `.deb` or `.rpm`

#### Scenario: Versions apart
- **WHEN** the tag `v0.27.0` is pushed
- **THEN** no file holds a desktop version that could differ from the tag: the desktop's build takes `v0.27.0`

#### Scenario: The desktop's version
- **WHEN** the release's desktop app runs `ad-manager-desktop --version`
- **THEN** it prints `v0.27.0`

### Requirement: One CI for both
Every pull request and push to `main` SHALL run the server's and the desktop app's CI, whatever the files changed.

#### Scenario: A server-only change
- **WHEN** a pull request changes only Go files
- **THEN** the desktop app's checks run too

### Requirement: Image on GitHub Packages
A tag `vX.Y.Z` SHALL publish the all-in-one image built from that tag to GitHub Packages as
`ghcr.io/jniltinho/ad-manager:X.Y.Z` and `:latest`, after the CI passed, labelled with the repository as its source.
A failed image push MUST NOT hold the release's files back.

#### Scenario: Image of a tag
- **WHEN** the tag `v0.31.0` is pushed and the CI passes
- **THEN** `ghcr.io/jniltinho/ad-manager:0.31.0` and `:latest` have the same digest, and the panel inside reports
  `v0.31.0`

#### Scenario: Linked to the repository
- **WHEN** the image is pushed
- **THEN** the package `ad-manager` is listed on the repository's Packages

#### Scenario: Push fails
- **WHEN** the image job fails
- **THEN** the release `v0.31.0` is still published with its packages and `checksums.txt`
