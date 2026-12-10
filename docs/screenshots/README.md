# Screenshots

The web panel (1600 × 900) and the desktop app (1280 × 800), captured at 2× (3200 × 1800 and 2560 × 1600), on a
demo environment: the all-in-one image
([docker.md](../docker.md)) with the fictitious domain **`domain.local`**, seeded by `scripts/demo-seed.sh`
(18 users, 8 groups, 4 OUs, 8 computers, 6 shares, backups and a sync job). **Classic blue (XP)** theme, company
"Example Company Ltd". How to retake them is at the end of this page.

## Web panel

### Sign-in and overview

| Sign in | Home |
|---|---|
| ![Sign in](01-login.png) | ![Home](02-home.png) |

### Users

| List (clickable status, one column per action) | Reset password |
|---|---|
| ![Users](03-users.png) | ![Reset password](04-reset-password.png) |

| New user | Delete (type the login to confirm) |
|---|---|
| ![New user](05-new-user.png) | ![Confirm delete](06-confirm-delete.png) |

### Self-service password link

| Send a link (validity) | Link generated |
|---|---|
| ![Validity](21-password-link-validity.png) | ![Link generated](22-password-link-generated.png) |

| The link's page (the user picks the password) |  |
|---|---|
| ![Link page](25-password-link-page.png) |  |

### Groups, OUs and computers

| Groups | Group members |
|---|---|
| ![Groups](07-groups.png) | ![Members](08-group-members.png) |

| OUs | GPOs (links and backup) |
|---|---|
| ![OUs](09-ous.png) | ![GPOs](26-gpos.png) |

| Computers | Domain DNS |
|---|---|
| ![Computers](10-computers.png) | ![DNS](27-dns.png) |

| A computer's SMB sessions |  |
|---|---|
| ![Sessions](28-smb-sessions.png) |  |

### Shares

| Per file server (size and full control) | Edit (Windows permissions and history) |
|---|---|
| ![Shares](11-shares.png) | ![Edit](12-edit-share.png) |

### Backup and sync

| Backup (DC, file server and panel) | Sync (jobs and runs) |
|---|---|
| ![Backup](29-backup.png) | ![Sync](30-sync.png) |

| Wizard — source and connection test | Wizard — what to copy |
|---|---|
| ![Source](31-sync-wizard.png) | ![What to copy](32-sync-wizard-what-to-copy.png) |

| Run log (a long log scrolls inside the modal) | SSH terminal (Backup › Terminal, switched on in Settings) |
|---|---|
| ![Run log](33-sync-log.png) | ![Terminal](34-terminal.png) |

| SSH terminal — host key on the first connection |  |
|---|---|
| ![Host key](35-terminal-hostkey.png) |  |

### Policy, import and logs

| Password policy (Users → Password policy) | Import/export |
|---|---|
| ![Policy](13-password-policy.png) | ![Import/export](14-import-export.png) |

| Logs — audit | Logs — a server's Samba log |
|---|---|
| ![Audit](15-logs-audit.png) | ![Samba](16-logs-samba.png) |

| Logs — the panel's HTTP log |  |
|---|---|
| ![HTTP](23-logs-http.png) |  |

### Settings, language, API and queues

| Settings (tabs: General, Company, Directory, Password policy, Panel server, Agents) | Portuguese UI |
|---|---|
| ![Settings](17-settings.png) | ![Português](18-portuguese-users.png) |

| Swagger (`/swagger`, switched on in Settings) | Queues (asynqmon, administrators only) |
|---|---|
| ![Swagger](24-swagger.png) | ![asynqmon](19-asynqmon.png) |

| QHD (2560 × 1440, automatic zoom) | Settings › Directory (`config.toml` `[ad]`, applied by the agent) |
|---|---|
| ![QHD](20-qhd.png) | ![Directory](36-settings-directory.png) |

| Settings › Password policy (maximum age: when passwords expire) | |
|---|---|
| ![Password policy](37-settings-password-policy.png) | |

### Browser-based setup

The wizard that prepares a new server (Samba, DC or file server) before a domain exists. Fictitious data (the
panel has no domain yet): `frontend/tests/visual/setup-shots.mjs`.

| 1. Access (code from the terminal) | 2. This server |
|---|---|
| ![Access](setup-1-access.png) | ![Server](setup-2-server.png) |

| 3. Role | 4. Details (with errors) |
|---|---|
| ![Role](setup-3-role.png) | ![Errors](setup-4-details-errors.png) |

| 4. Details | 5. Review |
|---|---|
| ![Details](setup-5-details.png) | ![Review](setup-6-review.png) |

| 6. Installing | Done |
|---|---|
| ![Installing](setup-7-installing.png) | ![Done](setup-8-done.png) |

### Themes

![Themes](themes.jpg)

## Desktop app

The desktop app ([`desktop/`](../../desktop/README.md), Go + Wails v3: the web panel's own pages in a native window),
1280 × 800 at 2× (2560 × 1600), Classic blue. Its pages are the web's (above), so these show what is its own: the first
run's Configure, the certificate to trust, and the panel in the window. The screenshots of the archived Fyne and Rust
apps were removed with them.

| Configure (first run) | Trust the panel's certificate |
|---|---|
| ![Configure](desktop-01-configure.png) | ![Certificate](desktop-02-certificate.png) |

| Sign in | Home |
|---|---|
| ![Sign in](desktop-03-signin.png) | ![Home](desktop-04-home.png) |

| Users | |
|---|---|
| ![Users](desktop-05-users.png) | |

They are retaken with `make desktop-shots` (the demo panel `desktop/tools/demopanel`, no domain needed).

## How to retake them

Everything runs locally, with passwords only in environment variables.

1. Start the all-in-one image with the fictitious domain (LDAPS published on `127.0.0.1` only, for the seed):

   ```bash
   read -rs -p 'Administrator password: ' AD_ADMIN_PASSWORD; export AD_ADMIN_PASSWORD; echo
   ```

   ```bash
   docker run -d --name adm-docs --hostname dc1 --cap-add SYS_ADMIN -p 127.0.0.1:18443:8443 -p 127.0.0.1:16636:636 -e AD_DOMAIN=domain.local -e AD_ADMIN_PASSWORD -e AD_PUBLIC_PORT=18443 jniltinho/ad-manager
   ```

2. Seed it (users, groups, OUs, computers and shares):

   ```bash
   AD_TEST_PASSWORD="$AD_ADMIN_PASSWORD" AD_DOMAIN=domain.local AD_URL=ldaps://127.0.0.1:16636 CONTAINER=adm-docs PANEL_URL=https://127.0.0.1:18443 scripts/demo-seed.sh
   ```

   In the panel's Settings: theme **Classic blue (XP)**, company "Example Company Ltd". Run a backup and create a sync job
   (inside the container the machine account gets no Kerberos ticket: use **User and password** with a test
   account).

3. Web panel (Playwright's Chrome):

   ```bash
   (cd frontend && DOCS_PASS="$AD_ADMIN_PASSWORD" DOCS_SYNC_PASS='<test account password>' node tests/visual/docs-shots.mjs ../docs/screenshots)
   ```

   `35-terminal-hostkey` and `34-terminal` (in that order: 34 trusts the key) need **SSH terminal** on in Settings and an `sshd` in the container (`apt-get install
   openssh-server`, `PermitRootLogin yes`, a root password for the demo only), passed as `DOCS_SSH_PASS`; without it
   those shots fail and the others go on.

4. Setup (fictitious data, after `npm run build`):

   ```bash
   (cd frontend && node tests/visual/setup-shots.mjs /tmp/setup classic-blue)
   ```

   and copy `setup-classic-blue-N-*.png` as `setup-N-*.png`.

   The Sync page (`30-sync.png`) and its run-log modal (`33-sync-log.png`) are captured the same way, from fixtures
   (a running run and finished ones with their end and duration; a finished preview run with a very long dry-run log;
   no agent is called), after `npm run build`:

   ```bash
   (cd frontend && node tests/visual/sync-log-shot.mjs ../docs/screenshots classic-blue)
   ```

   and rename `sync-classic-blue-page.png` to `30-sync.png` and `sync-classic-blue-log.png` to `33-sync-log.png`
   (`docs-shots.mjs` also takes a `30-sync`, from the container's real runs: keep the fixture one).

5. Desktop app: the real app (a Linux build at GDK_SCALE=2 under a private Xvfb, driven with xdotool) against the
   demo panel `desktop/tools/demopanel` (`domain.local`, Example Company Ltd, Classic blue), on the host — WebKit's
   sandbox does not run in Docker. It needs `libwebkitgtk-6.0-4`, `xvfb`, `xdotool` and ImageMagick:

   ```bash
   make desktop-shots
   ```

6. Theme mosaics (`themes.jpg` and `docs/img/conformity/`): `BASELINE=1 npx playwright test` in `frontend/`, then
   `python3 scripts/theme-mosaics.py`. Its desktop column came from the archived Rust app's live test
   (`archive/desktop-rust/`); the desktop app now draws the web's own pages, so the web column is its look too.
