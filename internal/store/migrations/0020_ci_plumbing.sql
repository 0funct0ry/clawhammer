-- 0020_ci_plumbing: Secrets, Variables, Artifacts, caches, schedules and standalone Runners (M14).

CREATE TABLE secrets (
  id          TEXT PRIMARY KEY,
  scope_kind  TEXT NOT NULL,            -- repo|owner
  scope_id    TEXT NOT NULL,
  name        TEXT NOT NULL,
  ciphertext  TEXT NOT NULL,            -- base64
  nonce       TEXT NOT NULL,            -- base64
  key_version INTEGER NOT NULL DEFAULT 1,
  purpose     TEXT NOT NULL DEFAULT 'pipeline',  -- pipeline|mirror
  created_by  TEXT NOT NULL DEFAULT '',
  created_at  {{ts}} NOT NULL,
  updated_by  TEXT NOT NULL DEFAULT '',
  updated_at  {{ts}} NOT NULL
);
CREATE UNIQUE INDEX secrets_scope_name ON secrets (scope_kind, scope_id, name);

CREATE TABLE variables (
  id          TEXT PRIMARY KEY,
  scope_kind  TEXT NOT NULL,
  scope_id    TEXT NOT NULL,
  name        TEXT NOT NULL,
  value       TEXT NOT NULL,
  created_by  TEXT NOT NULL DEFAULT '',
  created_at  {{ts}} NOT NULL,
  updated_by  TEXT NOT NULL DEFAULT '',
  updated_at  {{ts}} NOT NULL
);
CREATE UNIQUE INDEX variables_scope_name ON variables (scope_kind, scope_id, name);

CREATE TABLE artifacts (
  id          TEXT PRIMARY KEY,
  repo_id     TEXT NOT NULL REFERENCES repos(id) ON DELETE CASCADE,
  run_id      TEXT NOT NULL REFERENCES runs(id) ON DELETE CASCADE,
  job_id      TEXT NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
  name        TEXT NOT NULL,
  kind        TEXT NOT NULL DEFAULT 'file',
  blob_key    TEXT NOT NULL,
  size        INTEGER NOT NULL DEFAULT 0,
  sha256      TEXT NOT NULL DEFAULT '',
  file_count  INTEGER NOT NULL DEFAULT 0,
  status      TEXT NOT NULL DEFAULT 'available',
  expires_at  {{ts}},
  created_at  {{ts}} NOT NULL
);
CREATE UNIQUE INDEX artifacts_job_name ON artifacts (job_id, name);
CREATE INDEX artifacts_repo_expires ON artifacts (repo_id, expires_at);

CREATE TABLE caches (
  id           TEXT PRIMARY KEY,
  repo_id      TEXT NOT NULL REFERENCES repos(id) ON DELETE CASCADE,
  scope        TEXT NOT NULL,
  key          TEXT NOT NULL,
  version      TEXT NOT NULL,
  size         INTEGER NOT NULL DEFAULT 0,
  sha256       TEXT NOT NULL DEFAULT '',
  blob_key     TEXT NOT NULL,
  created_at   {{ts}} NOT NULL,
  last_used_at {{ts}} NOT NULL
);
CREATE UNIQUE INDEX caches_unique ON caches (repo_id, scope, key, version);
CREATE INDEX caches_repo_used ON caches (repo_id, last_used_at);

CREATE TABLE schedules (
  id            TEXT PRIMARY KEY,
  pipeline_id   TEXT NOT NULL,
  repo_id       TEXT NOT NULL REFERENCES repos(id) ON DELETE CASCADE,
  pipeline_stem TEXT NOT NULL,
  entry_index   INTEGER NOT NULL DEFAULT 0,
  cron          TEXT NOT NULL,
  timezone      TEXT NOT NULL DEFAULT 'UTC',
  branch        TEXT NOT NULL DEFAULT '',
  ref           TEXT NOT NULL DEFAULT '',
  next_at       {{ts}},
  last_fired_at {{ts}},
  last_run_id   TEXT NOT NULL DEFAULT ''
);
CREATE INDEX schedules_next ON schedules (next_at);
CREATE UNIQUE INDEX schedules_entry ON schedules (repo_id, pipeline_stem, entry_index);

CREATE TABLE runner_registration_tokens (
  id         TEXT PRIMARY KEY,
  scope      TEXT NOT NULL,             -- site|owner|repo
  scope_id   TEXT NOT NULL DEFAULT '',
  token_hash TEXT NOT NULL,
  created_by TEXT NOT NULL DEFAULT '',
  created_at {{ts}} NOT NULL,
  expires_at {{ts}} NOT NULL,
  used_at    {{ts}},
  runner_id  TEXT NOT NULL DEFAULT ''
);
CREATE UNIQUE INDEX runner_reg_tokens_hash ON runner_registration_tokens (token_hash);

ALTER TABLE runners ADD COLUMN scope TEXT NOT NULL DEFAULT 'site';
ALTER TABLE runners ADD COLUMN scope_id TEXT NOT NULL DEFAULT '';
ALTER TABLE runners ADD COLUMN token_hash TEXT NOT NULL DEFAULT '';
ALTER TABLE runners ADD COLUMN disabled INTEGER NOT NULL DEFAULT 0;
ALTER TABLE runners ADD COLUMN protocol INTEGER NOT NULL DEFAULT 1;
ALTER TABLE runners ADD COLUMN created_by TEXT NOT NULL DEFAULT '';
CREATE INDEX runners_scope ON runners (scope, scope_id);

ALTER TABLE runs ADD COLUMN secrets_allowed INTEGER NOT NULL DEFAULT 1;
ALTER TABLE jobs ADD COLUMN cache_results TEXT NOT NULL DEFAULT '[]';
