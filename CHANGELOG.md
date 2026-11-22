# Changelog

## Unreleased

- M1 SHELL: application shell with mock data, CLI skeleton, flag registry, Gin server with embedded SPA.
- M1 SHELL: web UI rebuilt to match the approved mockup (stylesheet, top bar, rail with Repositories and Teams, all views and mock data); Instrument Sans and JetBrains Mono self-hosted.
- M2 FOUNDATION: SQLite/Postgres store with in-tree migrations (`clawhammer migrate status|up`), full `[config]` reference with unknown-key errors, data dir + `master.key`, first-run setup (UI and `clawhammer admin bootstrap`), argon2id sign-in with sessions, CSRF and lockout, registration modes with invite links, personal accounts at `/<username>`, `clawhammer admin user create|list|disable|promote`, `/readyz`; the web UI now uses real data for setup, sign-in, registration, Home header, account menu, user profile, settings and admin Users/Invites.
- M3 REPO-HTTP: Repositories (create empty or with README/.gitignore/license/AGENTS.md, list, view, update), the built-in Git engine on go-git v6 (ADR 0003) with smart HTTP clone/fetch/push (no `git` binary, no hooks, quarantine + connectivity + limits receive-pack pipeline, per-Repository ref lock), Personal Access Tokens (Settings › Tokens, Bearer and Basic auth, `repo:read`/`repo:write` scopes, optional Repository restriction), `clawhammer auth login|status|logout` and `clawhammer repo create|list|view|clone`, a distroless hermetic test (`make hermetic`). Deviation: fetch honours protocol v2 (go-git v0/v1 lacks deepen).
