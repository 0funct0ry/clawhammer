-- 0007_pull_requests: Pull Requests on top of the shared Issue number sequence (M8, SPEC §5.2, §9.3).

CREATE TABLE pull_requests (
  issue_id       TEXT PRIMARY KEY REFERENCES issues(id) ON DELETE CASCADE,
  head_repo_id   TEXT NOT NULL REFERENCES repos(id) ON DELETE CASCADE,
  head_ref       TEXT NOT NULL,
  head_sha       TEXT NOT NULL,
  base_ref       TEXT NOT NULL,
  base_sha       TEXT NOT NULL,
  merge_base     TEXT NOT NULL DEFAULT '',
  is_draft       INTEGER NOT NULL DEFAULT 0,
  merged_at      {{ts}},
  merged_by      TEXT REFERENCES principals(id),
  merge_sha      TEXT NOT NULL DEFAULT '',
  merge_strategy TEXT NOT NULL DEFAULT '',
  mergeable      TEXT NOT NULL DEFAULT 'unknown' CHECK (mergeable IN ('clean', 'conflict', 'unknown')),
  mergeable_reason TEXT NOT NULL DEFAULT '',
  conflicts      TEXT NOT NULL DEFAULT '[]'
);

CREATE INDEX pull_requests_head ON pull_requests (head_repo_id, head_ref);
CREATE INDEX pull_requests_base ON pull_requests (base_ref);

-- Per-Repository pull request settings; a missing row means the defaults.
CREATE TABLE repo_pull_settings (
  repo_id                TEXT PRIMARY KEY REFERENCES repos(id) ON DELETE CASCADE,
  merge_strategies       TEXT NOT NULL DEFAULT 'merge,squash,rebase,ff',
  delete_branch_on_merge INTEGER NOT NULL DEFAULT 0
);
