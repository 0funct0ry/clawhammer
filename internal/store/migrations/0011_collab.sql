-- 0011_collab: pinned and lock reason on Issues, per-Issue subscriptions, auto-merge and
-- viewed-file marks on Pull Requests (M10.5, SPEC §19).

ALTER TABLE issues ADD COLUMN pinned_at {{ts}};
ALTER TABLE issues ADD COLUMN lock_reason TEXT NOT NULL DEFAULT '';

-- subscribed = 1 follows the thread, 0 mutes it; no row means "participating" defaults.
CREATE TABLE issue_subscriptions (
  issue_id     TEXT NOT NULL REFERENCES issues(id) ON DELETE CASCADE,
  principal_id TEXT NOT NULL REFERENCES principals(id) ON DELETE CASCADE,
  subscribed   INTEGER NOT NULL,
  created_at   {{ts}} NOT NULL,
  PRIMARY KEY (issue_id, principal_id)
);
CREATE INDEX issue_subscriptions_principal ON issue_subscriptions (principal_id);

ALTER TABLE pull_requests ADD COLUMN auto_merge INTEGER NOT NULL DEFAULT 0;
ALTER TABLE pull_requests ADD COLUMN auto_merge_strategy TEXT NOT NULL DEFAULT '';
ALTER TABLE pull_requests ADD COLUMN auto_merge_by TEXT REFERENCES principals(id);

CREATE TABLE pull_viewed_files (
  issue_id     TEXT NOT NULL REFERENCES issues(id) ON DELETE CASCADE,
  principal_id TEXT NOT NULL REFERENCES principals(id) ON DELETE CASCADE,
  path         TEXT NOT NULL,
  head_sha     TEXT NOT NULL,
  PRIMARY KEY (issue_id, principal_id, path)
);
