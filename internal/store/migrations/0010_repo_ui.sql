-- 0010_repo_ui: stars, watches, topics, website, branch trash and language cache (M10.4, SPEC §19).

ALTER TABLE repos ADD COLUMN website TEXT NOT NULL DEFAULT '';

CREATE TABLE repo_topics (
  repo_id TEXT NOT NULL REFERENCES repos(id) ON DELETE CASCADE,
  topic   TEXT NOT NULL,
  PRIMARY KEY (repo_id, topic)
);
CREATE INDEX repo_topics_topic ON repo_topics (topic);

CREATE TABLE stars (
  user_id    TEXT NOT NULL REFERENCES principals(id) ON DELETE CASCADE,
  repo_id    TEXT NOT NULL REFERENCES repos(id) ON DELETE CASCADE,
  created_at {{ts}} NOT NULL,
  PRIMARY KEY (user_id, repo_id)
);
CREATE INDEX stars_repo ON stars (repo_id);

CREATE TABLE watches (
  user_id    TEXT NOT NULL REFERENCES principals(id) ON DELETE CASCADE,
  repo_id    TEXT NOT NULL REFERENCES repos(id) ON DELETE CASCADE,
  mode       TEXT NOT NULL CHECK (mode IN ('participating', 'all', 'ignore', 'custom')),
  created_at {{ts}} NOT NULL,
  PRIMARY KEY (user_id, repo_id)
);
CREATE INDEX watches_repo ON watches (repo_id);

CREATE TABLE branch_trash (
  repo_id    TEXT NOT NULL REFERENCES repos(id) ON DELETE CASCADE,
  name       TEXT NOT NULL,
  sha        TEXT NOT NULL,
  deleted_by TEXT NOT NULL,
  deleted_at {{ts}} NOT NULL,
  PRIMARY KEY (repo_id, name)
);

CREATE TABLE repo_languages (
  repo_id    TEXT PRIMARY KEY REFERENCES repos(id) ON DELETE CASCADE,
  commit_sha TEXT NOT NULL,
  stats      TEXT NOT NULL
);
