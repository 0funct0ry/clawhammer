-- 0003_ssh_keys: SSH public keys (M4). A row is either a User key (principal_id set) or a
-- deploy key bound to one Repository (repo_id set); never both, never neither.

CREATE TABLE ssh_keys (
  id           TEXT PRIMARY KEY,
  principal_id TEXT REFERENCES principals(id) ON DELETE CASCADE,
  repo_id      TEXT REFERENCES repos(id) ON DELETE CASCADE,
  title        TEXT NOT NULL,
  fingerprint  TEXT NOT NULL UNIQUE,
  public_key   TEXT NOT NULL,
  read_only    INTEGER NOT NULL DEFAULT 1,
  created_by   TEXT REFERENCES principals(id) ON DELETE SET NULL,
  last_used_at {{ts}},
  created_at   {{ts}} NOT NULL,
  CHECK ((principal_id IS NULL) <> (repo_id IS NULL))
);
CREATE INDEX ssh_keys_principal ON ssh_keys(principal_id);
CREATE INDEX ssh_keys_repo ON ssh_keys(repo_id);
