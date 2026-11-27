-- 0014_user_settings: public profile fields, per-user preferences and secondary emails (M10.6, SPEC §19).

ALTER TABLE users ADD COLUMN bio TEXT NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN website TEXT NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN location TEXT NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN theme TEXT NOT NULL DEFAULT 'system';
ALTER TABLE users ADD COLUMN tab_size INTEGER NOT NULL DEFAULT 4;
ALTER TABLE users ADD COLUMN diff_view TEXT NOT NULL DEFAULT 'unified';

-- Secondary addresses. The primary address stays in users.email (it is the sign-in identity).
CREATE TABLE user_emails (
  id          TEXT PRIMARY KEY,
  user_id     TEXT NOT NULL REFERENCES users(principal_id) ON DELETE CASCADE,
  email       TEXT NOT NULL UNIQUE,
  token_hash  TEXT NOT NULL DEFAULT '',
  verified_at {{ts}},
  created_at  {{ts}} NOT NULL
);
CREATE INDEX user_emails_user ON user_emails (user_id);
