---
title: "Personal Access Tokens"
---

A Personal Access Token (PAT, `cwh_pat_` followed by 32 characters) authenticates the CLI, the REST API and Git over HTTP (as the password; the token is also accepted as the user name with an empty password, as in `https://<token>@host/owner/repo.git`).

Create one under **Settings › Tokens**. The secret is shown once; only its SHA-256 and a short prefix are stored.

| Scope | Allows |
|---|---|
| `repo:read` | clone and read Repositories |
| `repo:write` | push (implies read) |
| `repo:admin` | change Repository settings (implies write and read) |
| `issues:write`, `pipelines:write`, `secrets:write`, `org:admin`, `admin`, `mcp` | accepted now, enforced as those features land |

A token acts as you: it can never do more than your own account can. Tokens cannot create or revoke tokens; use the web UI for that.

```bash
echo "$TOKEN" | clawhammer auth login --host forge.example.com
curl -H "Authorization: Bearer $TOKEN" https://forge.example.com/api/v1/repos
```

Credentials from `clawhammer auth login` are stored in `$XDG_CONFIG_HOME/clawhammer/hosts.toml` (default `~/.config/clawhammer/hosts.toml`) (mode 0600).
