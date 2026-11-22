-- 0006_issue_search: full-text index over Issues and their comments (Postgres: tsvector + GIN).
-- The SQLite variant (FTS5, unicode61) is in 0006_issue_search.sqlite.sql. The index is kept in
-- sync by the service layer inside the same transaction as the write.

CREATE TABLE issue_search (
  issue_id TEXT PRIMARY KEY REFERENCES issues(id) ON DELETE CASCADE,
  repo_id  TEXT NOT NULL,
  doc      TEXT NOT NULL,
  tsv      tsvector NOT NULL
);

CREATE INDEX issue_search_tsv ON issue_search USING GIN (tsv);
