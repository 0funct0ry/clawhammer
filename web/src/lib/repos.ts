/** Repository shapes returned by /api/v1/repos. */

export interface Repo {
  id: string;
  owner: string;
  owner_kind?: "user" | "org";
  name: string;
  description: string;
  visibility: "public" | "internal" | "private";
  default_branch: string;
  is_archived: boolean;
  is_template?: boolean;
  archived_at?: string;
  /** Set by the server once forks and mirrors exist (M18); absent means a source Repository. */
  is_fork?: boolean;
  is_mirror?: boolean;
  empty: boolean;
  size_bytes: number;
  pushed_at: string | null;
  created_at: string;
}

/** Open totals shown in the Repository header (GET /repos/{o}/{r}). */
export interface RepoCounts { open_issues: number; open_pulls: number; releases: number }

/** Header data from GET /repos/{o}/{r} `social`: topics, website, counts and the viewer's own star/watch state. */
export interface RepoSocial {
  topics: string[];
  website: string;
  stars: number;
  watchers: number;
  forks: number;
  starred: boolean;
  /** The viewer's watch mode, "" when not watching. */
  watching: "" | "participating" | "all" | "ignore" | "custom";
}

/** Summary-bar numbers of the Code view (GET /repos/{o}/{r} `stats`). */
export interface RepoStats { commits: number; branches: number; tags: number }

export interface RepoResponse { repo: Repo; forked_from?: { owner: string; name: string }; generated_from?: { owner: string; name: string }; clone: { http: string; ssh?: string }; counts?: RepoCounts; social?: RepoSocial; stats?: RepoStats; features?: RepoFeatures }

/** Per-Repository feature switches (GET /repos/{o}/{r}/features). A switched-off feature has no tab in the Repository header. */
export interface RepoFeatures { issues: boolean; pulls: boolean; releases: boolean; pipelines: boolean }

/** A Personal Access Token as listed by GET /user/tokens (the secret is only returned at creation). */
export interface Token {
  id: string;
  name: string;
  prefix: string;
  scopes: string[];
  repo_ids: string[] | null;
  expires_at: string | null;
  last_used_at: string | null;
  created_at: string;
}

/** An SSH public key: a User's key or a Repository deploy key (GET /user/keys, GET /repos/{o}/{r}/deploy_keys). */
export interface SshKey {
  id: string;
  title: string;
  fingerprint: string;
  public_key: string;
  key_type: string;
  read_only: boolean;
  last_used_at: string | null;
  created_at: string;
}
