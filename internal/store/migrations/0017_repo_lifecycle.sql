-- 0017_repo_lifecycle: archive time, template origin, fork uniqueness and Repository transfer requests (M11).

ALTER TABLE repos ADD COLUMN archived_at {{ts}};
ALTER TABLE repos ADD COLUMN template_from_id TEXT;
CREATE INDEX repos_forked_from ON repos (forked_from_id);
CREATE UNIQUE INDEX repos_one_fork_per_owner ON repos (owner_id, forked_from_id) WHERE forked_from_id IS NOT NULL;

CREATE TABLE repo_transfers (
  id           TEXT PRIMARY KEY,
  repo_id      TEXT NOT NULL REFERENCES repos(id) ON DELETE CASCADE,
  from_owner   TEXT NOT NULL,
  to_kind      TEXT NOT NULL,
  to_id        TEXT NOT NULL,
  to_slug      TEXT NOT NULL,
  new_name     TEXT NOT NULL DEFAULT '',
  requested_by TEXT NOT NULL,
  status       TEXT NOT NULL DEFAULT 'pending',
  created_at   {{ts}} NOT NULL,
  expires_at   {{ts}} NOT NULL,
  resolved_at  {{ts}}
);
CREATE INDEX repo_transfers_target ON repo_transfers (to_kind, to_id, status);
CREATE UNIQUE INDEX repo_transfers_one_pending ON repo_transfers (repo_id) WHERE status = 'pending';
