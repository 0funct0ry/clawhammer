-- 0022_events_webhooks: event bus columns, Webhooks, notifications, idempotency (M16). Watch levels reuse `watches` (0010).

ALTER TABLE events ADD COLUMN seq INTEGER NOT NULL DEFAULT 0;
ALTER TABLE events ADD COLUMN visibility TEXT NOT NULL DEFAULT 'public';
ALTER TABLE events ADD COLUMN delivered_at {{ts}};
UPDATE events SET seq = (SELECT COUNT(*) FROM events e2
  WHERE e2.created_at < events.created_at OR (e2.created_at = events.created_at AND e2.id <= events.id));
CREATE UNIQUE INDEX events_seq ON events(seq);

CREATE TABLE webhooks (
  id                   TEXT PRIMARY KEY,
  scope_kind           TEXT NOT NULL CHECK (scope_kind IN ('repo', 'org')),
  scope_id             TEXT NOT NULL,
  name                 TEXT NOT NULL DEFAULT '',
  url                  TEXT NOT NULL,
  format               TEXT NOT NULL DEFAULT 'json' CHECK (format IN ('json', 'slack', 'discord', 'mattermost')),
  content_type         TEXT NOT NULL DEFAULT 'json',
  secret_enc           TEXT NOT NULL DEFAULT '',
  secret_set           INTEGER NOT NULL DEFAULT 0,
  events               TEXT NOT NULL DEFAULT '["*"]',
  branch_filter        TEXT NOT NULL DEFAULT '[]',
  active               INTEGER NOT NULL DEFAULT 1,
  consecutive_failures INTEGER NOT NULL DEFAULT 0,
  disabled_reason      TEXT NOT NULL DEFAULT '',
  created_by           TEXT NOT NULL DEFAULT '',
  created_at           {{ts}} NOT NULL,
  updated_at           {{ts}} NOT NULL
);
CREATE INDEX webhooks_scope ON webhooks(scope_kind, scope_id);

CREATE TABLE webhook_deliveries (
  id                    TEXT PRIMARY KEY,
  webhook_id            TEXT NOT NULL REFERENCES webhooks(id) ON DELETE CASCADE,
  event_id              TEXT NOT NULL DEFAULT '',
  event_type            TEXT NOT NULL,
  attempt               INTEGER NOT NULL DEFAULT 0,
  status                TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'success', 'failed', 'retrying')),
  request_headers       TEXT NOT NULL DEFAULT '{}',
  request_body          TEXT NOT NULL DEFAULT '',
  response_status       INTEGER NOT NULL DEFAULT 0,
  response_headers      TEXT NOT NULL DEFAULT '{}',
  response_body_excerpt TEXT NOT NULL DEFAULT '',
  error                 TEXT NOT NULL DEFAULT '',
  latency_ms            INTEGER NOT NULL DEFAULT 0,
  redelivery_of         TEXT NOT NULL DEFAULT '',
  next_attempt_at       {{ts}},
  created_at            {{ts}} NOT NULL
);
CREATE INDEX webhook_deliveries_hook ON webhook_deliveries(webhook_id, created_at);
CREATE INDEX webhook_deliveries_due ON webhook_deliveries(status, next_attempt_at);
CREATE UNIQUE INDEX webhook_deliveries_event ON webhook_deliveries(webhook_id, event_id)
  WHERE event_id <> '' AND redelivery_of = '';

CREATE TABLE notifications (
  id           TEXT PRIMARY KEY,
  principal_id TEXT NOT NULL REFERENCES principals(id) ON DELETE CASCADE,
  repo_id      TEXT NOT NULL DEFAULT '',
  subject_kind TEXT NOT NULL CHECK (subject_kind IN ('issue', 'pull', 'run', 'repo', 'review')),
  subject_id   TEXT NOT NULL,
  subject_ref  TEXT NOT NULL DEFAULT '',
  reason       TEXT NOT NULL,
  title        TEXT NOT NULL DEFAULT '',
  url          TEXT NOT NULL DEFAULT '',
  state        TEXT NOT NULL DEFAULT 'unread' CHECK (state IN ('unread', 'read', 'done')),
  pinned       INTEGER NOT NULL DEFAULT 0,
  event_id     TEXT NOT NULL DEFAULT '',
  actor_id     TEXT NOT NULL DEFAULT '',
  created_at   {{ts}} NOT NULL,
  updated_at   {{ts}} NOT NULL
);
CREATE UNIQUE INDEX notifications_subject ON notifications(principal_id, subject_kind, subject_id);
CREATE INDEX notifications_inbox ON notifications(principal_id, state, updated_at);

CREATE TABLE notification_prefs (
  principal_id TEXT NOT NULL REFERENCES principals(id) ON DELETE CASCADE,
  reason       TEXT NOT NULL,
  enabled      INTEGER NOT NULL DEFAULT 1,
  PRIMARY KEY (principal_id, reason)
);

CREATE TABLE idempotency_keys (
  principal_id TEXT NOT NULL,
  key          TEXT NOT NULL,
  method       TEXT NOT NULL,
  path         TEXT NOT NULL,
  body_hash    TEXT NOT NULL,
  status       INTEGER NOT NULL DEFAULT 0,
  response     TEXT NOT NULL DEFAULT '',
  created_at   {{ts}} NOT NULL,
  PRIMARY KEY (principal_id, key)
);
CREATE INDEX idempotency_keys_created ON idempotency_keys(created_at);
