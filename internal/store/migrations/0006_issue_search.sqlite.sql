-- 0006_issue_search (SQLite): FTS5 with the unicode61 tokenizer.

CREATE VIRTUAL TABLE issue_search USING fts5(issue_id UNINDEXED, repo_id UNINDEXED, doc, tokenize = 'unicode61');
