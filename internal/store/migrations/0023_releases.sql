-- 0023_releases: Releases, assets, archive cache and Pipeline-attached release state (M17).

CREATE TABLE releases (
  id                     TEXT PRIMARY KEY,
  repo_id                TEXT NOT NULL REFERENCES repos(id) ON DELETE CASCADE,
  tag                    TEXT NOT NULL,
  target_sha             TEXT NOT NULL DEFAULT '',
  target_ref             TEXT NOT NULL DEFAULT '',
  title                  TEXT NOT NULL DEFAULT '',
  notes                  TEXT NOT NULL DEFAULT '',
  is_draft               INTEGER NOT NULL DEFAULT 1,
  is_prerelease          INTEGER NOT NULL DEFAULT 0,
  latest_mode            TEXT NOT NULL DEFAULT 'auto',   -- auto|pin|never
  tag_created_by_release INTEGER NOT NULL DEFAULT 0,
  author_id              TEXT NOT NULL DEFAULT '',        -- '' for system
  author_kind            TEXT NOT NULL DEFAULT 'user',    -- user|agent|system
  created_via            TEXT NOT NULL DEFAULT 'ui',      -- ui|api|cli|pipeline
  source_run_id          TEXT NOT NULL DEFAULT '',
  created_at             {{ts}} NOT NULL,
  updated_at             {{ts}} NOT NULL,
  published_at           {{ts}}
);
CREATE UNIQUE INDEX releases_tag ON releases (repo_id, tag);
CREATE UNIQUE INDEX releases_pin ON releases (repo_id) WHERE latest_mode = 'pin';
CREATE INDEX releases_pub ON releases (repo_id, is_draft, published_at);

CREATE TABLE release_assets (
  id                 TEXT PRIMARY KEY,
  release_id         TEXT NOT NULL REFERENCES releases(id) ON DELETE CASCADE,
  name               TEXT NOT NULL,
  blob_key           TEXT NOT NULL,
  size               INTEGER NOT NULL DEFAULT 0,
  sha256             TEXT NOT NULL DEFAULT '',
  content_type       TEXT NOT NULL DEFAULT 'application/octet-stream',
  downloads          INTEGER NOT NULL DEFAULT 0,
  state              TEXT NOT NULL DEFAULT 'uploading',   -- uploading|available
  uploader_id        TEXT NOT NULL DEFAULT '',
  source_artifact_id TEXT NOT NULL DEFAULT '',
  created_at         {{ts}} NOT NULL
);
CREATE UNIQUE INDEX release_assets_name ON release_assets (release_id, name);
CREATE INDEX release_assets_state ON release_assets (state, created_at);

CREATE TABLE archive_cache (
  repo_id       TEXT NOT NULL REFERENCES repos(id) ON DELETE CASCADE,
  tree_sha      TEXT NOT NULL,
  format        TEXT NOT NULL,
  prefix_hash   TEXT NOT NULL,
  blob_key      TEXT NOT NULL,
  size          INTEGER NOT NULL DEFAULT 0,
  sha256        TEXT NOT NULL DEFAULT '',
  created_at    {{ts}} NOT NULL,
  last_used_at  {{ts}} NOT NULL,
  pinned        INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (repo_id, tree_sha, format, prefix_hash)
);
CREATE INDEX archive_cache_used ON archive_cache (pinned, last_used_at);

CREATE TABLE run_releases (
  run_id          TEXT PRIMARY KEY REFERENCES runs(id) ON DELETE CASCADE,
  repo_id         TEXT NOT NULL REFERENCES repos(id) ON DELETE CASCADE,
  release_id      TEXT NOT NULL DEFAULT '',
  status          TEXT NOT NULL,                           -- ok|failed|skipped
  message         TEXT NOT NULL DEFAULT '',
  assets_attached INTEGER NOT NULL DEFAULT 0,
  finished_at     {{ts}} NOT NULL
);
CREATE INDEX run_releases_repo ON run_releases (repo_id);
