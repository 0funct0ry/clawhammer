-- 0015_repo_features: per-Repository feature switches and the Pull Request template edited in settings (M10.6).

CREATE TABLE repo_features (
  repo_id   TEXT PRIMARY KEY REFERENCES repos(id) ON DELETE CASCADE,
  issues    INTEGER NOT NULL DEFAULT 1,
  pulls     INTEGER NOT NULL DEFAULT 1,
  releases  INTEGER NOT NULL DEFAULT 1,
  pipelines INTEGER NOT NULL DEFAULT 1
);

ALTER TABLE repo_pull_settings ADD COLUMN template TEXT NOT NULL DEFAULT '';
