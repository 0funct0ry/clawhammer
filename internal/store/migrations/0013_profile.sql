-- 0013_profile: pinned repositories on a user's profile (M10.6, SPEC §19). At most 6 per user (enforced by the service).

CREATE TABLE pinned_repos (
  user_id    TEXT NOT NULL REFERENCES principals(id) ON DELETE CASCADE,
  repo_id    TEXT NOT NULL REFERENCES repos(id) ON DELETE CASCADE,
  position   INTEGER NOT NULL,
  created_at {{ts}} NOT NULL,
  PRIMARY KEY (user_id, repo_id)
);
