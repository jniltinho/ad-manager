## 1. Web panel

- [x] 1.1 `components/PasswordPolicyForm.vue`: the policy fields, load, confirm and save (emits `saved`); the Users
      dialog wraps it in the Modal.
- [x] 1.2 `pages/Settings.vue`: the Password policy tab (`?tab=password`) with the form and "Save policy".
- [x] 1.3 Expiry notice with a maximum age above 0; pt-BR entry in `locales/pt-BR/policy.js`.

## 2. Docs and checks

- [x] 2.1 `tests/visual/docs-shots.mjs`: `37-settings-password-policy`; `docs/screenshots/README.md` row.
- [x] 2.2 Retake `13-password-policy`, `17-settings`, `36-settings-directory` and take `37-settings-password-policy`
      (2×, Classic blue, `domain.local` demo).
- [x] 2.3 CHANGELOG; `make check && make test && make build`.
- [x] 2.4 Check the tab in the browser against the test Samba (`make samba-up`).
