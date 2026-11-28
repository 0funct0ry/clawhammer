-- 0016_conformance: Organization profile, Organization-scoped audit rows and commit authors (M10.7).

ALTER TABLE orgs ADD COLUMN avatar_blob TEXT;
ALTER TABLE orgs ADD COLUMN website TEXT NOT NULL DEFAULT '';
ALTER TABLE orgs ADD COLUMN location TEXT NOT NULL DEFAULT '';

ALTER TABLE audit_log ADD COLUMN org_id TEXT;
CREATE INDEX audit_log_org ON audit_log (org_id, at);

ALTER TABLE commit_index ADD COLUMN author_email TEXT;
ALTER TABLE commit_index ADD COLUMN author_at {{ts}};
