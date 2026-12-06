-- 0027_leases: time-bounded locks on Issues, branches and paths (M22).

CREATE TABLE leases (
  id              TEXT PRIMARY KEY,
  repo_id         TEXT NOT NULL REFERENCES repos(id) ON DELETE CASCADE,
  holder_id       TEXT NOT NULL REFERENCES principals(id) ON DELETE CASCADE,
  target_kind     TEXT NOT NULL CHECK (target_kind IN ('issue', 'branch', 'path')),
  target          TEXT NOT NULL,
  purpose         TEXT NOT NULL DEFAULT '',
  acquired_at     {{ts}} NOT NULL,
  expires_at      {{ts}} NOT NULL,
  renew_count     INTEGER NOT NULL DEFAULT 0,
  released_at     {{ts}},
  released_reason TEXT NOT NULL DEFAULT ''
);
CREATE INDEX leases_repo_active ON leases(repo_id, released_at, expires_at);
CREATE INDEX leases_holder ON leases(holder_id, released_at);
