-- 0028_plans_trajectories: Plan revisions and Trajectories (M23).

CREATE TABLE plans (
  id            TEXT PRIMARY KEY,
  repo_id       TEXT NOT NULL REFERENCES repos(id) ON DELETE CASCADE,
  number        INTEGER NOT NULL,
  revision      INTEGER NOT NULL,
  status        TEXT NOT NULL CHECK (status IN ('proposed', 'approved', 'changes_requested', 'rejected', 'superseded')),
  author_id     TEXT NOT NULL REFERENCES principals(id) ON DELETE CASCADE,
  doc           TEXT NOT NULL,
  decided_by    TEXT NOT NULL DEFAULT '',
  decision_note TEXT NOT NULL DEFAULT '',
  auto_approved INTEGER NOT NULL DEFAULT 0,
  created_at    {{ts}} NOT NULL,
  decided_at    {{ts}},
  UNIQUE (repo_id, number, revision)
);
CREATE INDEX plans_repo_status ON plans(repo_id, status);

CREATE TABLE trajectories (
  id          TEXT PRIMARY KEY,
  repo_id     TEXT NOT NULL REFERENCES repos(id) ON DELETE CASCADE,
  pr_number   INTEGER NOT NULL DEFAULT 0,
  run_number  INTEGER NOT NULL DEFAULT 0,
  agent       TEXT NOT NULL DEFAULT '',
  client      TEXT NOT NULL DEFAULT '',
  model       TEXT NOT NULL DEFAULT '',
  started_at  {{ts}},
  uploaded_by TEXT NOT NULL REFERENCES principals(id) ON DELETE CASCADE,
  summary     TEXT NOT NULL,
  steps       TEXT NOT NULL,
  bytes       INTEGER NOT NULL DEFAULT 0,
  created_at  {{ts}} NOT NULL
);
CREATE INDEX trajectories_pr ON trajectories(repo_id, pr_number);
CREATE INDEX trajectories_run ON trajectories(repo_id, run_number);
