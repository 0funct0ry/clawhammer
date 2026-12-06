---
title: "Backup & restore"
---

`clawhammer dump` writes one archive, `clawhammer-dump-<timestamp>.tar.zst`, that holds everything needed to rebuild an instance. `clawhammer restore` rebuilds it, on the same database engine or on another one: this is also the migration path between SQLite and Postgres.

## What a dump contains

| Part | Notes |
|---|---|
| Database | A logical export, one JSON Lines file per table (`db/<table>.jsonl`), the same on SQLite and Postgres. Taken inside one read transaction, so it is a consistent snapshot. |
| Repositories | Every bare Repository, copied file by file. Each is held under its ref lock only long enough to record the refs and the list of object files. Accepted packs never change, so the copy is consistent while pushes continue. If maintenance replaces a pack during the copy, the snapshot is taken again. |
| Release assets | Always included. |
| Artifacts and Job logs | Only with `--include-artifacts`. |
| Config file | The one clawhammer actually loaded (see the search order in [Configuration](/reference/configuration/)), if there is one. |
| `master.key` | **Excluded** unless you pass `--include-master-key`. The archive then holds the key that decrypts every Secret, so protect it like a password. |
| Manifest | `manifest.json`: clawhammer version, schema version, row counts and a SHA-256 for every file. |

Search indexes (`issue_search`) are not dumped; the schema keeps them in step as Issues change.

## Take a dump

```bash
clawhammer dump -O /backups
```

```bash
clawhammer dump -O /backups/nightly.tar.zst --include-artifacts
```

`-O/--output` is a file or a directory (the default name is used inside a directory). The server can keep running. Keep `master.key` somewhere safe and separate: without it, restored Secrets and Webhook signing secrets cannot be decrypted.

## Restore

Restore needs an **empty** instance: an empty data directory and an empty database.

```bash
clawhammer restore /backups/clawhammer-dump-20261206T021700Z.tar.zst -d /var/lib/clawhammer
```

What it does, in order:

1. Unpacks into a staging directory inside the data directory and verifies every checksum. A truncated or altered archive stops here and changes nothing.
2. Migrates the target database to the current schema. An archive made by a newer clawhammer than the one restoring is refused.
3. Loads every table in one transaction. If anything fails, the database is left empty.
4. Moves Repositories and release assets into place, and `master.key` when the archive has one.
5. Writes the config file to the path given by `--config`, or to `$XDG_CONFIG_HOME/clawhammer/clawhammer.toml`. An existing file is never overwritten: the archived copy is saved next to it as `clawhammer.toml.restored`.

`--force/-f` clears the existing rows and Repositories first. Use it only when you mean to replace the instance.

### From SQLite to Postgres

Point the restore at the new database and start the server with the same URL afterwards:

```bash
clawhammer restore dump.tar.zst -d /var/lib/clawhammer -D 'postgres://clawhammer:secret@db/clawhammer'
```

```bash
clawhammer server -d /var/lib/clawhammer -D 'postgres://clawhammer:secret@db/clawhammer'
```

Going from Postgres to SQLite works the same way. Timestamps are written as RFC 3339 UTC strings in the dump and converted for the target.

## Verify a restore

Check each Repository with the built-in integrity check, which verifies object hashes, ref targets and connectivity:

```bash
clawhammer admin repo check <owner>/<repo>
```

A Repository restored from a dump passes it; a damaged one prints each problem and exits non-zero.

## Rotating the master key

`clawhammer admin rotate-master-key` (server stopped) generates a new `master.key`, re-encrypts every Secret and Webhook signing secret in one transaction and keeps the old key as `master.key.bak`. If anything fails, nothing changes. Take a dump first, and delete `master.key.bak` once you have verified the instance. Older dumps hold secrets encrypted with the old key, so keep the matching key with each dump.
