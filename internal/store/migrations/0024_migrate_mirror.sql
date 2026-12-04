-- 0024_migrate_mirror: Migration and Mirrors (M18).

ALTER TABLE repos ADD COLUMN migration_state TEXT NOT NULL DEFAULT 'none';   -- none|migrating|failed

CREATE TABLE migrations (
  id                   TEXT PRIMARY KEY,
  requested_by         TEXT NOT NULL REFERENCES principals(id),
  owner_kind           TEXT NOT NULL,
  owner_id             TEXT NOT NULL,
  repo_id              TEXT NOT NULL DEFAULT '',
  provider             TEXT NOT NULL,                 -- github|gitea|forgejo|git
  source_url           TEXT NOT NULL,
  api_base_url         TEXT NOT NULL DEFAULT '',
  source_owner         TEXT NOT NULL DEFAULT '',
  source_name          TEXT NOT NULL DEFAULT '',
  items                TEXT NOT NULL DEFAULT '[]',
  as_mirror            INTEGER NOT NULL DEFAULT 0,
  sync_metadata        INTEGER NOT NULL DEFAULT 0,
  mirror_interval      INTEGER NOT NULL DEFAULT 0,
  visibility           TEXT NOT NULL DEFAULT 'private',
  status               TEXT NOT NULL DEFAULT 'queued', -- queued|running|completed|failed|cancelled
  phase                TEXT NOT NULL DEFAULT '',
  progress             TEXT NOT NULL DEFAULT '{}',
  warnings             TEXT NOT NULL DEFAULT '[]',
  warning_count        INTEGER NOT NULL DEFAULT 0,
  error                TEXT NOT NULL DEFAULT '',
  credential_secret_id TEXT NOT NULL DEFAULT '',
  token_login          TEXT NOT NULL DEFAULT '',
  username             TEXT NOT NULL DEFAULT '',
  created_at           {{ts}} NOT NULL,
  started_at           {{ts}},
  finished_at          {{ts}}
);
CREATE INDEX migrations_status ON migrations (status, created_at);
CREATE INDEX migrations_user ON migrations (requested_by, created_at);

CREATE TABLE migration_items (
  migration_id      TEXT NOT NULL REFERENCES migrations(id) ON DELETE CASCADE,
  kind              TEXT NOT NULL,
  remote_id         TEXT NOT NULL,
  remote_number     INTEGER,
  local_id          TEXT NOT NULL DEFAULT '',
  remote_updated_at {{ts}},
  PRIMARY KEY (migration_id, kind, remote_id)
);

CREATE TABLE migration_authors (
  migration_id       TEXT NOT NULL REFERENCES migrations(id) ON DELETE CASCADE,
  remote_login       TEXT NOT NULL,
  local_principal_id TEXT NOT NULL,
  PRIMARY KEY (migration_id, remote_login)
);

CREATE TABLE mirrors (
  id                   TEXT PRIMARY KEY,
  repo_id              TEXT NOT NULL REFERENCES repos(id) ON DELETE CASCADE,
  direction            TEXT NOT NULL,                 -- pull|push
  provider             TEXT NOT NULL DEFAULT 'git',
  remote_url           TEXT NOT NULL,
  username             TEXT NOT NULL DEFAULT '',
  api_base_url         TEXT NOT NULL DEFAULT '',
  source_owner         TEXT NOT NULL DEFAULT '',
  source_name          TEXT NOT NULL DEFAULT '',
  credential_secret_id TEXT NOT NULL DEFAULT '',
  public_key           TEXT NOT NULL DEFAULT '',
  ssh_host_key         TEXT NOT NULL DEFAULT '',
  enabled              INTEGER NOT NULL DEFAULT 1,
  status               TEXT NOT NULL DEFAULT 'idle',  -- idle|syncing|failed
  mirror_interval      INTEGER NOT NULL DEFAULT 28800,
  next_sync_at         {{ts}},
  last_sync_at         {{ts}},
  last_started_at      {{ts}},
  last_duration_ms     INTEGER NOT NULL DEFAULT 0,
  consecutive_failures INTEGER NOT NULL DEFAULT 0,
  last_error           TEXT NOT NULL DEFAULT '',
  last_result          TEXT NOT NULL DEFAULT '{}',
  sync_on_push         INTEGER NOT NULL DEFAULT 1,
  prune                INTEGER NOT NULL DEFAULT 1,
  trigger_pipelines    INTEGER NOT NULL DEFAULT 0,
  sync_metadata        INTEGER NOT NULL DEFAULT 0,
  dirty                INTEGER NOT NULL DEFAULT 0,
  metadata_cursor      TEXT NOT NULL DEFAULT '{}',
  created_by           TEXT NOT NULL DEFAULT '',
  created_at           {{ts}} NOT NULL,
  updated_at           {{ts}} NOT NULL
);
CREATE UNIQUE INDEX mirrors_one_pull ON mirrors (repo_id) WHERE direction = 'pull';
CREATE INDEX mirrors_due ON mirrors (enabled, next_sync_at);

CREATE TABLE mirror_items (
  mirror_id         TEXT NOT NULL REFERENCES mirrors(id) ON DELETE CASCADE,
  kind              TEXT NOT NULL,
  remote_id         TEXT NOT NULL,
  local_id          TEXT NOT NULL DEFAULT '',
  remote_updated_at {{ts}},
  PRIMARY KEY (mirror_id, kind, remote_id)
);

-- Provenance of imported content (NULL/empty for native rows).
ALTER TABLE issues          ADD COLUMN original_author     TEXT NOT NULL DEFAULT '';
ALTER TABLE issues          ADD COLUMN original_author_id  TEXT NOT NULL DEFAULT '';
ALTER TABLE issues          ADD COLUMN original_author_url TEXT NOT NULL DEFAULT '';
ALTER TABLE issues          ADD COLUMN original_provider   TEXT NOT NULL DEFAULT '';
ALTER TABLE issues          ADD COLUMN imported            INTEGER NOT NULL DEFAULT 0;
ALTER TABLE comments        ADD COLUMN original_author     TEXT NOT NULL DEFAULT '';
ALTER TABLE comments        ADD COLUMN original_author_id  TEXT NOT NULL DEFAULT '';
ALTER TABLE comments        ADD COLUMN original_author_url TEXT NOT NULL DEFAULT '';
ALTER TABLE comments        ADD COLUMN original_provider   TEXT NOT NULL DEFAULT '';
ALTER TABLE comments        ADD COLUMN imported            INTEGER NOT NULL DEFAULT 0;
ALTER TABLE reviews         ADD COLUMN original_author     TEXT NOT NULL DEFAULT '';
ALTER TABLE reviews         ADD COLUMN original_author_id  TEXT NOT NULL DEFAULT '';
ALTER TABLE reviews         ADD COLUMN original_author_url TEXT NOT NULL DEFAULT '';
ALTER TABLE reviews         ADD COLUMN original_provider   TEXT NOT NULL DEFAULT '';
ALTER TABLE reviews         ADD COLUMN imported            INTEGER NOT NULL DEFAULT 0;
ALTER TABLE review_comments ADD COLUMN original_author     TEXT NOT NULL DEFAULT '';
ALTER TABLE review_comments ADD COLUMN original_author_id  TEXT NOT NULL DEFAULT '';
ALTER TABLE review_comments ADD COLUMN original_author_url TEXT NOT NULL DEFAULT '';
ALTER TABLE review_comments ADD COLUMN original_provider   TEXT NOT NULL DEFAULT '';
ALTER TABLE review_comments ADD COLUMN imported            INTEGER NOT NULL DEFAULT 0;
ALTER TABLE releases        ADD COLUMN original_author     TEXT NOT NULL DEFAULT '';
ALTER TABLE releases        ADD COLUMN original_author_url TEXT NOT NULL DEFAULT '';
ALTER TABLE releases        ADD COLUMN original_provider   TEXT NOT NULL DEFAULT '';
ALTER TABLE releases        ADD COLUMN imported            INTEGER NOT NULL DEFAULT 0;
