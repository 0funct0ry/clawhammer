-- 0002_repos: Repositories and the commit index (M3).
-- owner_kind/owner_id anticipate Organizations (M6); for now owner_kind is always 'user'.

CREATE TABLE repos (
  id             TEXT PRIMARY KEY,
  owner_kind     TEXT NOT NULL DEFAULT 'user' CHECK (owner_kind IN ('user', 'org')),
  owner_id       TEXT NOT NULL,
  name           TEXT NOT NULL,
  description    TEXT NOT NULL DEFAULT '',
  visibility     TEXT NOT NULL DEFAULT 'private' CHECK (visibility IN ('public', 'internal', 'private')),
  default_branch TEXT NOT NULL DEFAULT 'main',
  is_archived    INTEGER NOT NULL DEFAULT 0,
  is_template    INTEGER NOT NULL DEFAULT 0,
  is_mirror      INTEGER NOT NULL DEFAULT 0,
  forked_from_id TEXT,
  size_bytes     INTEGER NOT NULL DEFAULT 0,
  pushed_at      {{ts}},
  agents_md_sha  TEXT NOT NULL DEFAULT '',
  deleted_at     {{ts}},
  created_at     {{ts}} NOT NULL,
  updated_at     {{ts}} NOT NULL
);
CREATE UNIQUE INDEX repos_owner_name ON repos(owner_id, lower(name));

CREATE TABLE commit_index (
  repo_id      TEXT NOT NULL REFERENCES repos(id) ON DELETE CASCADE,
  sha          TEXT NOT NULL,
  parents      TEXT NOT NULL DEFAULT '',
  generation   INTEGER NOT NULL DEFAULT 1,
  committed_at {{ts}} NOT NULL,
  PRIMARY KEY (repo_id, sha)
);

CREATE INDEX tokens_principal ON tokens(principal_id);
