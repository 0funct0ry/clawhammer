-- 0012_org_labels: Organization-wide labels (M10.6, SPEC §19). Repositories of the Organization may use them.

CREATE TABLE org_labels (
  id          TEXT PRIMARY KEY,
  org_id      TEXT NOT NULL REFERENCES orgs(id) ON DELETE CASCADE,
  name        TEXT NOT NULL,
  color       TEXT NOT NULL,
  description TEXT NOT NULL DEFAULT '',
  UNIQUE (org_id, name)
);
