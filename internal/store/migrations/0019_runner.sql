-- 0019_runner: Runs, Jobs, Steps, log segments and Runners (M13).

CREATE TABLE runs (
  id                TEXT PRIMARY KEY,
  repo_id           TEXT NOT NULL REFERENCES repos(id) ON DELETE CASCADE,
  number            INTEGER NOT NULL,
  pipeline_id       TEXT NOT NULL DEFAULT '',
  pipeline_stem     TEXT NOT NULL,
  pipeline_name     TEXT NOT NULL DEFAULT '',
  title             TEXT NOT NULL DEFAULT '',
  trigger           TEXT NOT NULL,
  trigger_event_id  TEXT,
  trigger_actor_id  TEXT NOT NULL DEFAULT '',
  ref               TEXT NOT NULL DEFAULT '',
  sha               TEXT NOT NULL,
  pr_id             TEXT NOT NULL DEFAULT '',
  head_repo_id      TEXT NOT NULL DEFAULT '',
  inputs            TEXT NOT NULL DEFAULT '{}',
  spec_snapshot     TEXT NOT NULL DEFAULT '{}',
  status            TEXT NOT NULL,
  conclusion        TEXT NOT NULL DEFAULT '',
  concurrency_group TEXT NOT NULL DEFAULT '',
  cancel_previous   INTEGER NOT NULL DEFAULT 0,
  rerun_of_run_id   TEXT NOT NULL DEFAULT '',
  approval          TEXT NOT NULL DEFAULT 'none',
  approved_by       TEXT NOT NULL DEFAULT '',
  approved_at       {{ts}},
  reason            TEXT NOT NULL DEFAULT '',
  queued_reason     TEXT NOT NULL DEFAULT '',
  created_at        {{ts}} NOT NULL,
  started_at        {{ts}},
  completed_at      {{ts}}
);
CREATE UNIQUE INDEX runs_repo_number ON runs (repo_id, number);
CREATE UNIQUE INDEX runs_trigger_event ON runs (trigger_event_id, pipeline_id) WHERE trigger_event_id IS NOT NULL;
CREATE INDEX runs_repo_created ON runs (repo_id, created_at DESC);
CREATE INDEX runs_repo_sha ON runs (repo_id, sha);
CREATE INDEX runs_repo_status ON runs (repo_id, status);
CREATE INDEX runs_pr ON runs (pr_id);
CREATE INDEX runs_group ON runs (repo_id, pipeline_stem, concurrency_group);

CREATE TABLE jobs (
  id                 TEXT PRIMARY KEY,
  run_id             TEXT NOT NULL REFERENCES runs(id) ON DELETE CASCADE,
  ord                INTEGER NOT NULL DEFAULT 0,
  key                TEXT NOT NULL,
  instance_id        TEXT NOT NULL DEFAULT '',
  name               TEXT NOT NULL DEFAULT '',
  check_name         TEXT NOT NULL DEFAULT '',
  matrix             TEXT NOT NULL DEFAULT '{}',
  needs              TEXT NOT NULL DEFAULT '[]',
  runner_id          TEXT NOT NULL DEFAULT '',
  attempt            INTEGER NOT NULL DEFAULT 1,
  status             TEXT NOT NULL,
  conclusion         TEXT NOT NULL DEFAULT '',
  reason             TEXT NOT NULL DEFAULT '',
  spec               TEXT NOT NULL DEFAULT '{}',
  queued_at          {{ts}},
  claimed_at         {{ts}},
  started_at         {{ts}},
  heartbeat_at       {{ts}},
  deadline_at        {{ts}},
  completed_at       {{ts}},
  cancel_requested   INTEGER NOT NULL DEFAULT 0,
  log_lines          INTEGER NOT NULL DEFAULT 0,
  log_bytes          INTEGER NOT NULL DEFAULT 0,
  log_truncated      INTEGER NOT NULL DEFAULT 0,
  reused_from_job_id TEXT NOT NULL DEFAULT ''
);
CREATE INDEX jobs_run ON jobs (run_id);
CREATE INDEX jobs_claim ON jobs (status, queued_at);

CREATE TABLE steps (
  id           TEXT PRIMARY KEY,
  job_id       TEXT NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
  idx          INTEGER NOT NULL,
  name         TEXT NOT NULL DEFAULT '',
  status       TEXT NOT NULL,
  conclusion   TEXT NOT NULL DEFAULT '',
  ignored      INTEGER NOT NULL DEFAULT 0,
  reason       TEXT NOT NULL DEFAULT '',
  exit_code    INTEGER NOT NULL DEFAULT 0,
  started_at   {{ts}},
  completed_at {{ts}}
);
CREATE UNIQUE INDEX steps_job_idx ON steps (job_id, idx);

CREATE TABLE log_segments (
  job_id           TEXT NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
  attempt          INTEGER NOT NULL DEFAULT 1,
  seq              INTEGER NOT NULL,
  blob_key         TEXT NOT NULL,
  first_line       INTEGER NOT NULL,
  last_line        INTEGER NOT NULL,
  bytes            INTEGER NOT NULL DEFAULT 0,
  compressed_bytes INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (job_id, attempt, seq)
);

CREATE TABLE runners (
  id              TEXT PRIMARY KEY,
  name            TEXT NOT NULL,
  kind            TEXT NOT NULL,
  executor        TEXT NOT NULL DEFAULT 'docker',
  labels          TEXT NOT NULL DEFAULT '[]',
  capabilities    TEXT NOT NULL DEFAULT '{}',
  version         TEXT NOT NULL DEFAULT '',
  os              TEXT NOT NULL DEFAULT '',
  arch            TEXT NOT NULL DEFAULT '',
  max_concurrency INTEGER NOT NULL DEFAULT 1,
  allow_shell     INTEGER NOT NULL DEFAULT 0,
  status          TEXT NOT NULL,
  status_detail   TEXT NOT NULL DEFAULT '',
  registered_at   {{ts}} NOT NULL,
  last_seen_at    {{ts}}
);
CREATE UNIQUE INDEX runners_embedded ON runners (kind) WHERE kind = 'embedded';
