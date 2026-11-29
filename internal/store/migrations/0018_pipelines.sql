-- 0018_pipelines: Pipeline index of the default branch, per-repository index state and commit statuses (M12).

CREATE TABLE pipelines (
  id              TEXT PRIMARY KEY,
  repo_id         TEXT NOT NULL REFERENCES repos(id) ON DELETE CASCADE,
  path            TEXT NOT NULL,
  stem            TEXT NOT NULL,
  name            TEXT NOT NULL,
  format          TEXT NOT NULL,
  last_parsed_sha TEXT NOT NULL DEFAULT '',
  blob_sha        TEXT NOT NULL DEFAULT '',
  last_error      TEXT NOT NULL DEFAULT '',
  triggers        TEXT NOT NULL DEFAULT '[]',
  job_count       INTEGER NOT NULL DEFAULT 0,
  errors          TEXT NOT NULL DEFAULT '[]',
  warnings        TEXT NOT NULL DEFAULT '[]',
  parsed_at       {{ts}} NOT NULL,
  deleted_at      {{ts}}
);
CREATE UNIQUE INDEX pipelines_repo_path ON pipelines (repo_id, path);
CREATE INDEX pipelines_repo_stem ON pipelines (repo_id, stem);

CREATE TABLE pipeline_index (
  repo_id   TEXT PRIMARY KEY REFERENCES repos(id) ON DELETE CASCADE,
  sha       TEXT NOT NULL,
  parsed_at {{ts}} NOT NULL
);

CREATE TABLE commit_statuses (
  id          TEXT PRIMARY KEY,
  repo_id     TEXT NOT NULL REFERENCES repos(id) ON DELETE CASCADE,
  sha         TEXT NOT NULL,
  context     TEXT NOT NULL,
  state       TEXT NOT NULL,
  description TEXT NOT NULL DEFAULT '',
  target_url  TEXT NOT NULL DEFAULT '',
  creator_id  TEXT,
  created_at  {{ts}} NOT NULL
);
CREATE INDEX commit_statuses_lookup ON commit_statuses (repo_id, sha, context, created_at);
