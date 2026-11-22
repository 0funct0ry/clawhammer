-- 0004_orgs: Organizations, Teams, collaborators and rename/transfer redirects (M6).
-- Organizations are not principals (principals.kind cannot be altered portably); they have
-- their own table and share the global slug namespace through the service layer.

CREATE TABLE orgs (
  id           TEXT PRIMARY KEY,
  slug         TEXT NOT NULL UNIQUE,
  display_name TEXT NOT NULL DEFAULT '',
  description  TEXT NOT NULL DEFAULT '',
  settings     TEXT NOT NULL DEFAULT '{}',
  created_at   {{ts}} NOT NULL
);

CREATE TABLE org_members (
  org_id       TEXT NOT NULL REFERENCES orgs(id) ON DELETE CASCADE,
  principal_id TEXT NOT NULL REFERENCES principals(id) ON DELETE CASCADE,
  role         TEXT NOT NULL CHECK (role IN ('owner', 'member')),
  created_at   {{ts}} NOT NULL,
  PRIMARY KEY (org_id, principal_id)
);

CREATE TABLE teams (
  id           TEXT PRIMARY KEY,
  org_id       TEXT NOT NULL REFERENCES orgs(id) ON DELETE CASCADE,
  slug         TEXT NOT NULL,
  name         TEXT NOT NULL DEFAULT '',
  default_role TEXT NOT NULL DEFAULT 'read' CHECK (default_role IN ('read', 'write', 'admin')),
  created_at   {{ts}} NOT NULL,
  UNIQUE (org_id, slug)
);

CREATE TABLE team_members (
  team_id      TEXT NOT NULL REFERENCES teams(id) ON DELETE CASCADE,
  principal_id TEXT NOT NULL REFERENCES principals(id) ON DELETE CASCADE,
  PRIMARY KEY (team_id, principal_id)
);

CREATE TABLE repo_access (
  repo_id      TEXT NOT NULL REFERENCES repos(id) ON DELETE CASCADE,
  subject_kind TEXT NOT NULL CHECK (subject_kind IN ('principal', 'team')),
  subject_id   TEXT NOT NULL,
  role         TEXT NOT NULL CHECK (role IN ('read', 'write', 'admin')),
  PRIMARY KEY (repo_id, subject_kind, subject_id)
);

CREATE INDEX repo_access_subject ON repo_access(subject_kind, subject_id);

CREATE TABLE slug_redirects (
  slug       TEXT PRIMARY KEY,
  owner_kind TEXT NOT NULL CHECK (owner_kind IN ('user', 'org')),
  owner_id   TEXT NOT NULL,
  expires_at {{ts}} NOT NULL
);

CREATE TABLE repo_redirects (
  owner_slug TEXT NOT NULL,
  name       TEXT NOT NULL,
  repo_id    TEXT NOT NULL REFERENCES repos(id) ON DELETE CASCADE,
  expires_at {{ts}} NOT NULL,
  PRIMARY KEY (owner_slug, name)
);
