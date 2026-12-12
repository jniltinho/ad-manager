## ADDED Requirements

### Requirement: A failed download is not a success
A backup or quarantine file download streamed from an agent SHALL answer a 5xx status when the agent's answer
fails before its first byte, and MUST NOT answer `200 OK` with an empty body. An answer that is empty by its own
framing (`Content-Length: 0`, such as an empty quarantined file) is not a failure.

#### Scenario: Agent drops the connection before the first byte
- **WHEN** an operator downloads a backup and the agent sends its headers with `Content-Length: 100`, then closes
  the connection without a byte of the archive
- **THEN** the panel answers a 5xx status, without the archive's `Content-Disposition`, and the browser does not save
  an empty file as the backup

#### Scenario: Empty file
- **WHEN** the agent answers `200` with `Content-Length: 0` (an empty quarantined file)
- **THEN** the panel answers `200` with an empty body

#### Scenario: Normal download
- **WHEN** the agent sends the whole archive
- **THEN** the panel answers `200` with the archive, its `Content-Disposition` and `X-Backup-SHA256`
