import { EMPTY_REPO, ORG, REPO } from "./seed-data";

/** One screen of MOCKUP.html's "All screens" list mapped to its route in the real app, seeded with the northwind / atlas-api dataset. `anon` screens are rendered signed out. */
export interface ScreenRoute { name: string; path: string; anon?: boolean }

const r = `/${ORG}/${REPO}`;
export const SCREENS: ScreenRoute[] = [
  // Global
  { name: "dashboard", path: "/" },
  { name: "explore-repos", path: "/explore/repos" },
  { name: "explore-users", path: "/explore/users" },
  { name: "explore-orgs", path: "/explore/orgs" },
  { name: "notifications", path: "/notifications" },
  { name: "issues-global", path: "/issues" },
  { name: "pulls-global", path: "/pulls" },
  { name: "milestones-global", path: "/milestones" },
  { name: "new-repo", path: "/new/repo" },
  { name: "new-org", path: "/new/org" },
  { name: "new-migrate", path: "/new/migrate" },
  { name: "starred", path: "/-/starred" },
  // Repository
  { name: "code", path: r },
  { name: "empty-repo", path: `/${ORG}/${EMPTY_REPO}` },
  { name: "file-view", path: `${r}/blob/main/main.go` },
  { name: "blame", path: `${r}/blame/main/main.go` },
  { name: "edit-file", path: `${r}/edit/main/main.go` },
  { name: "new-file", path: `${r}/new/main` },
  { name: "commits", path: `${r}/commits/main` },
  { name: "branches", path: `${r}/branches` },
  { name: "tags", path: `${r}/tags` },
  { name: "compare", path: `${r}/compare/main...fix/retry-backoff` },
  { name: "activity", path: `${r}/activity` },
  // Issues and Pull Requests
  { name: "issues", path: `${r}/issues` },
  { name: "issue", path: `${r}/issues/1` },
  { name: "new-issue", path: `${r}/issues/new` },
  { name: "labels", path: `${r}/labels` },
  { name: "milestones", path: `${r}/milestones` },
  { name: "pulls", path: `${r}/pulls` },
  { name: "pull-conversation", path: `${r}/pulls/3` },
  { name: "pull-commits", path: `${r}/pulls/3/commits` },
  { name: "pull-checks", path: `${r}/pulls/3/checks` },
  { name: "pull-files", path: `${r}/pulls/3/files` },
  // Runs and releases (empty states until M13 / M17)
  { name: "runs", path: "/runs" },
  { name: "repo-runs", path: `${r}/runs` },
  { name: "pipeline-editor", path: `${r}/pipeline/edit` },
  { name: "releases", path: `${r}/releases` },
  { name: "new-release", path: `${r}/releases/new` },
  { name: "leases", path: "/leases" },
  // Settings
  { name: "repo-settings", path: `${r}/settings` },
  { name: "repo-settings-collaborators", path: `${r}/settings/collaborators` },
  { name: "repo-settings-branches", path: `${r}/settings/branches` },
  { name: "repo-settings-webhooks", path: `${r}/settings/webhooks` },
  { name: "repo-settings-secrets", path: `${r}/settings/secrets` },
  { name: "user-settings-profile", path: "/settings/profile" },
  { name: "user-settings-tokens", path: "/settings/tokens" },
  { name: "user-settings-keys", path: "/settings/keys" },
  { name: "user-settings-appearance", path: "/settings/appearance" },
  // Organization and profiles
  { name: "org", path: `/${ORG}` },
  { name: "org-members", path: `/${ORG}/-/members` },
  { name: "org-teams", path: `/${ORG}/-/teams` },
  { name: "org-settings", path: `/${ORG}/-/settings/organization` },
  { name: "org-audit-log", path: `/${ORG}/-/settings/audit-log` },
  { name: "user-profile", path: "/daniel" },
  // Admin and sign in
  { name: "admin-dashboard", path: "/admin/dashboard" },
  { name: "admin-users", path: "/admin/users" },
  { name: "admin-runners", path: "/admin/runners" },
  { name: "admin-configuration", path: "/admin/configuration" },
  { name: "admin-audit-log", path: "/admin/audit-log" },
  { name: "sign-in", path: "/sign-in", anon: true },
  { name: "not-found", path: "/no/such/page/here" },
];

export const THEMES = ["light", "dark"] as const;
export const WIDTHS = [{ name: "375", width: 375, height: 812 }, { name: "768", width: 768, height: 1024 }, { name: "1440", width: 1440, height: 900 }] as const;
