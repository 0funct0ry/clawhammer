# Changelog

## Unreleased

- M1 SHELL: application shell with mock data, CLI skeleton, flag registry, Gin server with embedded SPA.
- M1 SHELL: web UI rebuilt to match the approved mockup (stylesheet, top bar, rail with Repositories and Teams, all views and mock data); Instrument Sans and JetBrains Mono self-hosted.
- M2 FOUNDATION: SQLite/Postgres store with in-tree migrations (`clawhammer migrate status|up`), full `[config]` reference with unknown-key errors, data dir + `master.key`, first-run setup (UI and `clawhammer admin bootstrap`), argon2id sign-in with sessions, CSRF and lockout, registration modes with invite links, personal accounts at `/<username>`, `clawhammer admin user create|list|disable|promote`, `/readyz`; the web UI now uses real data for setup, sign-in, registration, Home header, account menu, user profile, settings and admin Users/Invites.
