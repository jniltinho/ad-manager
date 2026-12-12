## ADDED Requirements

### Requirement: JSON media type in any case
Requests whose JSON body is read by Echo's binder (the panel's login, the agent's backup start) SHALL accept the
`Content-Type` media type in any letter case, as HTTP defines media types case-insensitive.

#### Scenario: Login with a mixed-case media type
- **WHEN** a client signs in with `Content-Type: Application/JSON` and valid credentials
- **THEN** the panel answers `200` with a session, not `400` or `415`
