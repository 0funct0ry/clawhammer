---
title: "Quickstart (5 minutes)"
---

## 1. Start the server

```bash
clawhammer server
```

On an empty data directory (`~/.local/share/clawhammer` by default) clawhammer creates the directory layout, a 32-byte `master.key` (mode 0600), the SQLite database, and applies migrations. Until setup is complete every API route except `/healthz`, `/readyz` and `/api/v1/setup*` answers `503`.

## 2. Set up

Open `http://localhost:7420`. You land on **Set up clawhammer**: choose the first administrator's username, email and password, and the public URL. You are signed in when it finishes, and `/setup` disappears.

Headless alternative:

```bash
echo 'a-long-password' | clawhammer admin bootstrap --username boss --email boss@example.com --password-stdin
```

## 3. Add people

Registration is `invite` by default (`auth.registration`). As an administrator open **Site administration › Invites**, create an invite link and send it. The link works once and expires after 7 days. Every User gets a personal account at `/<username>`, which owns their Repositories.

```bash
echo 'another-long-password' | clawhammer admin user create --username bob --email bob@example.com --password-stdin
clawhammer admin user list
```
