-- 0021_failures: structured failures, findings parsed from reports and failing Steps (M15).

CREATE TABLE failures (
  id                TEXT PRIMARY KEY,
  repo_id           TEXT NOT NULL REFERENCES repos(id) ON DELETE CASCADE,
  run_id            TEXT NOT NULL REFERENCES runs(id) ON DELETE CASCADE,
  job_id            TEXT NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
  step_id           TEXT NOT NULL DEFAULT '',
  attempt           INTEGER NOT NULL DEFAULT 1,
  tool              TEXT NOT NULL DEFAULT '',
  kind              TEXT NOT NULL DEFAULT '',   -- test|lint|build|heuristic|report
  severity          TEXT NOT NULL DEFAULT 'error',
  test              TEXT NOT NULL DEFAULT '',
  path              TEXT NOT NULL DEFAULT '',
  line              INTEGER NOT NULL DEFAULT 0,
  col               INTEGER NOT NULL DEFAULT 0,
  end_line          INTEGER NOT NULL DEFAULT 0,
  rule              TEXT NOT NULL DEFAULT '',
  message           TEXT NOT NULL DEFAULT '',
  excerpt           TEXT NOT NULL DEFAULT '',
  occurrences       INTEGER NOT NULL DEFAULT 1,
  step_index        INTEGER NOT NULL DEFAULT -1,
  log_first         INTEGER NOT NULL DEFAULT 0,
  log_last          INTEGER NOT NULL DEFAULT 0,
  fingerprint       TEXT NOT NULL,
  first_seen_run    INTEGER NOT NULL DEFAULT 0,
  ord               INTEGER NOT NULL DEFAULT 0,
  created_at        {{ts}} NOT NULL
);
CREATE INDEX failures_run ON failures (run_id);
CREATE INDEX failures_job ON failures (job_id);
CREATE INDEX failures_fp ON failures (repo_id, fingerprint, created_at);
CREATE INDEX failures_path ON failures (repo_id, path);
