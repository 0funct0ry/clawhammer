/** Repository shapes returned by /api/v1/repos. */

export interface Repo {
  id: string;
  owner: string;
  name: string;
  description: string;
  visibility: "public" | "internal" | "private";
  default_branch: string;
  is_archived: boolean;
  empty: boolean;
  size_bytes: number;
  pushed_at: string | null;
  created_at: string;
}

export interface RepoResponse { repo: Repo; clone: { http: string; ssh?: string } }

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
