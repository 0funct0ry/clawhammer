-- 0025_agents: Agent principals (M20). principals.kind and tokens.kind already allow 'agent'.

CREATE TABLE agents (
  principal_id TEXT PRIMARY KEY REFERENCES principals(id) ON DELETE CASCADE,
  owner_kind   TEXT NOT NULL CHECK (owner_kind IN ('user', 'org')),
  owner_id     TEXT NOT NULL,
  sponsor_id   TEXT NOT NULL REFERENCES principals(id),
  provider     TEXT NOT NULL DEFAULT '',
  model        TEXT NOT NULL DEFAULT '',
  client       TEXT NOT NULL DEFAULT 'custom',
  capabilities TEXT NOT NULL DEFAULT '[]',
  quota        TEXT NOT NULL DEFAULT '{}',
  description  TEXT NOT NULL DEFAULT '',
  paused_at    {{ts}},
  pause_reason TEXT NOT NULL DEFAULT '',
  created_at   {{ts}} NOT NULL
);
CREATE INDEX agents_owner ON agents(owner_kind, owner_id);
CREATE INDEX agents_sponsor ON agents(sponsor_id);
