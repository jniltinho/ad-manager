## ADDED Requirements

### Requirement: Password policy tab
The Settings screen SHALL have a Password policy tab (`tab=password`) with the form of the Users screen's password
policy dialog: it shows the domain's default password policy and saves it through `PUT /api/policy` after the same
confirmation. With a maximum age above 0 the form MUST say that passwords expire after that many days, the
administrators' included.

#### Scenario: Open the tab by link
- **WHEN** an administrator opens `/settings?tab=password`
- **THEN** the Password policy tab is active and shows the domain's current values

#### Scenario: Passwords never expire
- **WHEN** the administrator sets the maximum age to 0, saves and confirms
- **THEN** `PUT /api/policy` carries `max_age_days: 0` and the expiry notice is not shown

#### Scenario: Expiry notice
- **WHEN** the domain's maximum age is 42 days
- **THEN** the form says that passwords expire after 42 days, the administrators' too

#### Scenario: Save refused
- **WHEN** the administrator sets a minimum age of 42 days with a maximum age of 42 days and saves
- **THEN** the server refuses with "values out of range" and the form keeps the typed values
