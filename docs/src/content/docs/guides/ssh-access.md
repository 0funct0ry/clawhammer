---
title: "Git over SSH"
---

clawhammer has a built-in SSH server (no `sshd`, no shell, no `git` binary on the server). It serves exactly four commands and nothing else: `git-upload-pack`, `git-receive-pack`, `git-upload-archive` and `clawhammer whoami`. Pushes go through the same receive-pack pipeline as HTTP pushes, so every rule that applies over HTTP applies over SSH.

## Add your key

Open **Settings › SSH keys › Add SSH key** and paste the content of your `.pub` file. Accepted types: ed25519, ecdsa, and RSA of at least 3072 bits. A key can belong to one account only.

```bash
ssh-keygen -t ed25519 -C "you@laptop"
cat ~/.ssh/id_ed25519.pub
```

Then clone with the SSH tab of the clone panel:

```bash
git clone ssh://git@forge.example.com:2222/you/atlas-api.git
ssh -p 2222 git@forge.example.com clawhammer whoami
```

The clone panel also shows the server's host key fingerprint so you can verify it on first connection.

## Deploy keys

A deploy key reaches **one Repository** and nothing else. Add it under **Repository settings › Access › Deploy keys**. Deploy keys are read-only unless you tick *Allow write access*. Only Repository admins can add or remove them.

## Server settings

```toml
[ssh]
enabled    = true
listen     = "127.0.0.1:2222"
host_key   = ""   # generated into <data>/ssh/host_ed25519 when empty
clone_host = ""   # host:port shown in clone URLs; derived from server.url when empty
```

`--ssh-listen/-S` overrides `ssh.listen`. Set `enabled = false` and SSH disappears from the UI and from clone URLs.

## The CLI over SSH

`clawhammer repo clone --ssh owner/name` (or `git_protocol = "ssh"` for the host in `hosts.toml`) uses a built-in SSH client; no `ssh` binary is needed. The key is taken from `CLAWHAMMER_SSH_KEY`, else `ssh_key` in `hosts.toml`, else `~/.ssh/id_ed25519`, `id_ecdsa` or `id_rsa`. The server host key is trusted on first use and remembered in `hosts.toml`; a changed key is refused.

## Limits

| Limit | Value |
|---|---|
| Concurrent connections | 100 |
| Handshake | 20 s |
| Idle connection | 10 min |
| Keys offered per connection | 6 |
| SSH keys per user | 50 |
