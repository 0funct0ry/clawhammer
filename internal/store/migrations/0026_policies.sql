-- 0026_policies: Autonomy Policies, quota accounting and the runaway guard (M21).

CREATE TABLE policies (
  id         TEXT PRIMARY KEY,
  scope_kind TEXT NOT NULL CHECK (scope_kind IN ('owner', 'repo')),
  scope_id   TEXT NOT NULL,
  document   TEXT NOT NULL DEFAULT '{}',
  version    INTEGER NOT NULL DEFAULT 1,
  updated_by TEXT NOT NULL DEFAULT '',
  updated_at {{ts}} NOT NULL,
  UNIQUE (scope_kind, scope_id)
);

CREATE TABLE quota_usage (
  agent_id       TEXT NOT NULL REFERENCES agents(principal_id) ON DELETE CASCADE,
  window_start   {{ts}} NOT NULL,
  api_calls      INTEGER NOT NULL DEFAULT 0,
  runner_seconds INTEGER NOT NULL DEFAULT 0,
  pushes         INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (agent_id, window_start)
);

CREATE TABLE quota_hits (
  agent_id TEXT NOT NULL REFERENCES agents(principal_id) ON DELETE CASCADE,
  rule     TEXT NOT NULL,
  at       {{ts}} NOT NULL
);
CREATE INDEX quota_hits_agent ON quota_hits(agent_id, at);

CREATE TABLE runaway_state (
  agent_id    TEXT PRIMARY KEY REFERENCES agents(principal_id) ON DELETE CASCADE,
  fingerprint TEXT NOT NULL DEFAULT '',
  streak      INTEGER NOT NULL DEFAULT 0,
  updated_at  {{ts}} NOT NULL
);
