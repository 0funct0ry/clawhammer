import type { Repo } from "./repos";

/** Shapes of the M10.3 global endpoints: /feed, /search/milestones, /explore/*. */
export interface FeedItem { id: string; type: "push" | "issue.opened" | "issue.closed" | "pull.opened" | "pull.merged" | "review.submitted" | "repo.created" | "release.published"; actor: string; owner: string; repo: string; number?: number; title?: string; ref?: string; created_at: string }
export interface FeedPage { items: FeedItem[]; next_cursor: string }
export interface MilestoneRef { id: string; title: string; description: string; due_on: string | null; state: "open" | "closed"; open_issues: number; closed_issues: number; owner: string; repo: string }
export interface MilestonePage { milestones: MilestoneRef[]; open_count: number; closed_count: number; next_cursor: string }
export interface ExploreUser { username: string; display_name: string; created_at: string }
export interface ExploreOrg { slug: string; display_name: string; description: string; repo_count: number; member_count: number }
export interface ExploreRepos { repos: Repo[]; next_cursor: string }

/** Past-tense sentence for a feed item's verb, e.g. "opened Pull Request". */
export const FEED_VERB: Record<FeedItem["type"], string> = {
  push: "pushed to", "issue.opened": "opened Issue", "issue.closed": "closed Issue", "pull.opened": "opened Pull Request",
  "pull.merged": "merged Pull Request", "review.submitted": "reviewed", "repo.created": "created Repository", "release.published": "published Release",
};
