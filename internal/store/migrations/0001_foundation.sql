-- 0001_foundation: identity, sessions, tokens, settings, audit, outbox, tasks.
-- {{ts}} expands to TEXT (SQLite) or TIMESTAMPTZ (Postgres).

CREATE TABLE principals (
  id           TEXT PRIMARY KEY,
  kind         TEXT NOT NULL CHECK (kind IN ('user', 'agent')),
  slug         TEXT NOT NULL UNIQUE,
  display_name TEXT NOT NULL DEFAULT '',
  avatar_blob  TEXT,
  created_at   {{ts}} NOT NULL,
  disabled_at  {{ts}}
);

CREATE TABLE users (
  principal_id  TEXT PRIMARY KEY REFERENCES principals(id) ON DELETE CASCADE,
  email         TEXT NOT NULL UNIQUE,
  password_hash TEXT NOT NULL,
  is_site_admin INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE sessions (
  id         TEXT PRIMARY KEY,
  user_id    TEXT NOT NULL REFERENCES users(principal_id) ON DELETE CASCADE,
  hash       TEXT NOT NULL UNIQUE,
  csrf       TEXT NOT NULL,
  expires_at {{ts}} NOT NULL,
  created_at {{ts}} NOT NULL,
  ua         TEXT NOT NULL DEFAULT '',
  ip         TEXT NOT NULL DEFAULT ''
);
CREATE INDEX sessions_user ON sessions(user_id);

CREATE TABLE tokens (
  id           TEXT PRIMARY KEY,
  principal_id TEXT NOT NULL REFERENCES principals(id) ON DELETE CASCADE,
  kind         TEXT NOT NULL CHECK (kind IN ('pat', 'agent', 'runner')),
  name         TEXT NOT NULL,
  prefix       TEXT NOT NULL,
  hash         TEXT NOT NULL UNIQUE,
  scopes       TEXT NOT NULL DEFAULT '[]',
  repo_ids     TEXT,
  expires_at   {{ts}},
  last_used_at {{ts}},
  created_at   {{ts}} NOT NULL
);

CREATE TABLE settings (
  key   TEXT PRIMARY KEY,
  value TEXT NOT NULL
);

CREATE TABLE invites (
  id         TEXT PRIMARY KEY,
  hash       TEXT NOT NULL UNIQUE,
  email      TEXT NOT NULL DEFAULT '',
  created_by TEXT NOT NULL REFERENCES users(principal_id) ON DELETE CASCADE,
  created_at {{ts}} NOT NULL,
  expires_at {{ts}} NOT NULL,
  used_at    {{ts}},
  used_by    TEXT REFERENCES users(principal_id) ON DELETE SET NULL
);

CREATE TABLE audit_log (
  id           TEXT PRIMARY KEY,
  actor_id     TEXT,
  on_behalf_of TEXT,
  action       TEXT NOT NULL,
  subject      TEXT NOT NULL DEFAULT '',
  decision     TEXT NOT NULL DEFAULT 'allow' CHECK (decision IN ('allow', 'deny')),
  rule         TEXT NOT NULL DEFAULT '',
  ip           TEXT NOT NULL DEFAULT '',
  at           {{ts}} NOT NULL
);
CREATE INDEX audit_log_at ON audit_log(at);

CREATE TABLE events (
  id         TEXT PRIMARY KEY,
  type       TEXT NOT NULL,
  owner_id   TEXT,
  repo_id    TEXT,
  actor_id   TEXT,
  payload    TEXT NOT NULL DEFAULT '{}',
  created_at {{ts}} NOT NULL
);
CREATE INDEX events_created ON events(created_at);

CREATE TABLE tasks (
  id         TEXT PRIMARY KEY,
  kind       TEXT NOT NULL,
  payload    TEXT NOT NULL DEFAULT '{}',
  status     TEXT NOT NULL DEFAULT 'queued',
  attempts   INTEGER NOT NULL DEFAULT 0,
  last_error TEXT NOT NULL DEFAULT '',
  run_at     {{ts}} NOT NULL,
  created_at {{ts}} NOT NULL,
  updated_at {{ts}} NOT NULL
);
CREATE INDEX tasks_due ON tasks(status, run_at);
