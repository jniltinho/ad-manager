## Why

A Samba domain is provisioned with a maximum password age of 42 days, and that age also applies to the
administrative accounts: on a production DC the administrators' passwords expired 42 days after the provision, and
the way out was `samba-tool domain passwordsettings set --max-pwd-age=0` over SSH. No file changes on the DC: the
value is the domain head's `maxPwdAge` attribute, which the panel already reads and writes (`GET/PUT /api/policy`),
but only from a dialog on the Users screen — not where an administrator looks for the domain's configuration.

## What Changes

- **Settings › Password policy**: a sixth Settings tab (`?tab=password`, between Directory and Panel server) with
  the domain's default password policy — complexity, minimum length, history, minimum and maximum age, lockout —
  and its own "Save policy", with the same confirmation as the dialog.
- **One form**: the fields move to `components/PasswordPolicyForm.vue`, used by the Users dialog and by the tab.
- **Expiry notice**: with a maximum age above 0 the form says that passwords expire after that many days, the
  administrators' too, and that Samba provisions a domain with 42 days.

## Out of scope

A per-user "password never expires" switch in the panel, a warning before an administrator's password expires,
fine-grained password policies (PSOs), and any change to `/api/policy`, the CLI or the MCP tools.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `settings`: the Password policy tab.
- `web-panel`: the password policy is changed in the Users dialog and in the Settings tab.

## Impact

`frontend/src/components/PasswordPolicyForm.vue` (new), `components/dialogs/PasswordPolicyDialog.vue`,
`pages/Settings.vue`, `locales/pt-BR/policy.js`, `tests/visual/docs-shots.mjs`, the Settings screenshots and
CHANGELOG. No server, API or `openapi.yaml` change: the tab uses `GET/PUT /api/policy`, whose rules stay in
`internal/ad`.
