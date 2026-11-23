-- 0008_reviews: code review on Pull Requests (M9, SPEC §9.3).

CREATE TABLE reviews (
  id           TEXT PRIMARY KEY,
  issue_id     TEXT NOT NULL REFERENCES issues(id) ON DELETE CASCADE,
  author_id    TEXT NOT NULL REFERENCES principals(id),
  state        TEXT NOT NULL CHECK (state IN ('pending', 'commented', 'approved', 'changes_requested', 'dismissed')),
  body         TEXT NOT NULL DEFAULT '',
  commit_sha   TEXT NOT NULL DEFAULT '',
  created_at   {{ts}} NOT NULL,
  submitted_at {{ts}},
  dismissed_by TEXT REFERENCES principals(id),
  dismissed_at {{ts}},
  dismiss_reason TEXT NOT NULL DEFAULT ''
);
CREATE INDEX reviews_issue ON reviews (issue_id, created_at);

CREATE TABLE review_comments (
  id          TEXT PRIMARY KEY,
  issue_id    TEXT NOT NULL REFERENCES issues(id) ON DELETE CASCADE,
  review_id   TEXT NOT NULL REFERENCES reviews(id) ON DELETE CASCADE,
  author_id   TEXT NOT NULL REFERENCES principals(id),
  parent_id   TEXT REFERENCES review_comments(id) ON DELETE CASCADE,
  path        TEXT NOT NULL,
  side        TEXT NOT NULL DEFAULT 'right' CHECK (side IN ('left', 'right')),
  line        INTEGER NOT NULL,
  start_line  INTEGER NOT NULL DEFAULT 0,
  commit_sha  TEXT NOT NULL,
  body        TEXT NOT NULL,
  outdated    INTEGER NOT NULL DEFAULT 0,
  resolved    INTEGER NOT NULL DEFAULT 0,
  resolved_by TEXT REFERENCES principals(id),
  applied     INTEGER NOT NULL DEFAULT 0,
  created_at  {{ts}} NOT NULL,
  edited_at   {{ts}}
);
CREATE INDEX review_comments_issue ON review_comments (issue_id, created_at);
CREATE INDEX review_comments_review ON review_comments (review_id);

CREATE TABLE review_requests (
  issue_id     TEXT NOT NULL REFERENCES issues(id) ON DELETE CASCADE,
  principal_id TEXT NOT NULL REFERENCES principals(id),
  source       TEXT NOT NULL DEFAULT 'manual' CHECK (source IN ('manual', 'codeowners')),
  requested_by TEXT REFERENCES principals(id),
  created_at   {{ts}} NOT NULL,
  PRIMARY KEY (issue_id, principal_id)
);
