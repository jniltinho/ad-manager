## ADDED Requirements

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
