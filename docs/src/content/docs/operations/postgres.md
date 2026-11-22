---
title: "Postgres"
---

SQLite is the default. To use Postgres 15+ set the database URL (flag `--database`/`-D`, env `CLAWHAMMER_DATABASE__URL`, or `[database] url`):

```bash
clawhammer server --database postgres://clawhammer:secret@db.internal/clawhammer
```

Migrations run automatically on start (disable with `--no-migrate`/`-M`). Inspect and apply them by hand:

```bash
clawhammer migrate status --database postgres://…
clawhammer migrate up     --database postgres://…
```

`master.key` and the repositories always live in the data directory, whatever the database.

The store test suite runs on SQLite always, and on Postgres when `CLAWHAMMER_TEST_POSTGRES_URL` is set (CI does this).
