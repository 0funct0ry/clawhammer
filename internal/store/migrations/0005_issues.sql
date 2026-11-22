-- 0005_issues: Issues, labels, milestones, comments/timeline, reactions (M7).
-- Issues and Pull Requests share one per-Repository number sequence (SPEC D-04).

CREATE TABLE repo_counters (
  repo_id TEXT NOT NULL REFERENCES repos(id) ON DELETE CASCADE,
  kind    TEXT NOT NULL CHECK (kind IN ('number', 'run')),
  next    INTEGER NOT NULL,
  PRIMARY KEY (repo_id, kind)
);

CREATE TABLE milestones (
  id          TEXT PRIMARY KEY,
  repo_id     TEXT NOT NULL REFERENCES repos(id) ON DELETE CASCADE,
  title       TEXT NOT NULL,
  description TEXT NOT NULL DEFAULT '',
  due_on      {{ts}},
  state       TEXT NOT NULL DEFAULT 'open' CHECK (state IN ('open', 'closed')),
  created_at  {{ts}} NOT NULL,
  UNIQUE (repo_id, title)
);

CREATE TABLE labels (
  id          TEXT PRIMARY KEY,
  repo_id     TEXT NOT NULL REFERENCES repos(id) ON DELETE CASCADE,
  name        TEXT NOT NULL,
  color       TEXT NOT NULL DEFAULT '888888',
  description TEXT NOT NULL DEFAULT '',
  UNIQUE (repo_id, name)
);

CREATE TABLE issues (
  id           TEXT PRIMARY KEY,
  repo_id      TEXT NOT NULL REFERENCES repos(id) ON DELETE CASCADE,
  number       INTEGER NOT NULL,
  kind         TEXT NOT NULL DEFAULT 'issue' CHECK (kind IN ('issue', 'pr')),
  title        TEXT NOT NULL,
  body         TEXT NOT NULL DEFAULT '',
  state        TEXT NOT NULL DEFAULT 'open' CHECK (state IN ('open', 'closed')),
  state_reason TEXT NOT NULL DEFAULT '',
  author_id    TEXT NOT NULL REFERENCES principals(id),
  milestone_id TEXT REFERENCES milestones(id) ON DELETE SET NULL,
  locked       INTEGER NOT NULL DEFAULT 0,
  comment_count INTEGER NOT NULL DEFAULT 0,
  created_at   {{ts}} NOT NULL,
  updated_at   {{ts}} NOT NULL,
  closed_at    {{ts}},
  UNIQUE (repo_id, number)
);

CREATE INDEX issues_repo_state ON issues (repo_id, state, updated_at);
CREATE INDEX issues_author ON issues (author_id);

CREATE TABLE issue_labels (
  issue_id TEXT NOT NULL REFERENCES issues(id) ON DELETE CASCADE,
  label_id TEXT NOT NULL REFERENCES labels(id) ON DELETE CASCADE,
  PRIMARY KEY (issue_id, label_id)
);

CREATE TABLE issue_assignees (
  issue_id     TEXT NOT NULL REFERENCES issues(id) ON DELETE CASCADE,
  principal_id TEXT NOT NULL REFERENCES principals(id) ON DELETE CASCADE,
  PRIMARY KEY (issue_id, principal_id)
);

CREATE INDEX issue_assignees_principal ON issue_assignees (principal_id);

CREATE TABLE comments (
  id         TEXT PRIMARY KEY,
  issue_id   TEXT NOT NULL REFERENCES issues(id) ON DELETE CASCADE,
  author_id  TEXT NOT NULL REFERENCES principals(id),
  body       TEXT NOT NULL DEFAULT '',
  kind       TEXT NOT NULL DEFAULT 'comment' CHECK (kind IN ('comment', 'event')),
  event      TEXT NOT NULL DEFAULT '',
  created_at {{ts}} NOT NULL,
  edited_at  {{ts}}
);

CREATE INDEX comments_issue ON comments (issue_id, created_at);

CREATE TABLE reactions (
  subject_kind TEXT NOT NULL CHECK (subject_kind IN ('issue', 'comment')),
  subject_id   TEXT NOT NULL,
  principal_id TEXT NOT NULL REFERENCES principals(id) ON DELETE CASCADE,
  emoji        TEXT NOT NULL,
  PRIMARY KEY (subject_kind, subject_id, principal_id, emoji)
);
