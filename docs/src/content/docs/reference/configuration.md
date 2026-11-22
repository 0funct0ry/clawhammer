---
title: "Configuration"
---

Precedence: **flags > environment > config file > defaults**. Environment variables use the `CLAWHAMMER_` prefix and `__` for nesting, for example `CLAWHAMMER_DATABASE__URL`. The config file is `--config`, then `./clawhammer.toml`, then `<data>/clawhammer.toml`. **Unknown keys are an error.**

```toml
[server]
url        = "http://localhost:7420"      # public base URL used in links
listen     = "127.0.0.1:7420"
data_dir   = "~/.local/share/clawhammer"
trusted_proxies = []                      # proxies whose X-Forwarded-For is trusted

[database]
url        = ""                           # default sqlite://<data>/clawhammer.db, or postgres://user:pass@host/db
max_open   = 8

[auth]
registration = "invite"                   # "open" | "invite" | "closed"
session_ttl  = "720h"
password_min = 10

[log]
level  = "info"                           # debug | info | warn | error
format = "text"                           # text | json
```

The remaining sections of the reference (`[ssh]`, `[git]`, `[storage]`, `[runner.embedded]`, `[pipelines]`, `[agents]`, `[mcp]`, `[metrics]`) are accepted and validated now; each takes effect in the milestone that introduces its feature.

Binding to a non-loopback address with `auth.registration = "open"`, or without an `https://` `server.url`, prints a warning at start.
