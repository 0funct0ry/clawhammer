-- 0009_protection: protection rules, GPG keys and signature cache (M10, SPEC §10).

CREATE TABLE protection_rules (
  id         TEXT PRIMARY KEY,
  repo_id    TEXT NOT NULL REFERENCES repos(id) ON DELETE CASCADE,
  kind       TEXT NOT NULL CHECK (kind IN ('branch', 'tag')),
  pattern    TEXT NOT NULL,
  rules      TEXT NOT NULL,
  priority   INTEGER NOT NULL DEFAULT 0,
  created_at {{ts}} NOT NULL,
  UNIQUE (repo_id, kind, pattern)
);
CREATE INDEX protection_rules_repo ON protection_rules (repo_id);

CREATE TABLE gpg_keys (
  id         TEXT PRIMARY KEY,
  user_id    TEXT NOT NULL REFERENCES principals(id) ON DELETE CASCADE,
  key_id     TEXT NOT NULL UNIQUE,
  armored    TEXT NOT NULL,
  emails     TEXT NOT NULL DEFAULT '[]',
  created_at {{ts}} NOT NULL
);
CREATE INDEX gpg_keys_user ON gpg_keys (user_id);

ALTER TABLE ssh_keys ADD COLUMN signing INTEGER NOT NULL DEFAULT 0;

CREATE TABLE commit_signatures (
  repo_id TEXT NOT NULL REFERENCES repos(id) ON DELETE CASCADE,
  sha     TEXT NOT NULL,
  state   TEXT NOT NULL CHECK (state IN ('verified', 'unverified', 'none')),
  signer  TEXT NOT NULL DEFAULT '',
  PRIMARY KEY (repo_id, sha)
);
