/** Webhook types and constants shared by the Webhooks settings components (M16). */

export interface Webhook {
  id: string; scope: "repo" | "org"; name: string; url: string; format: string; content_type: string;
  secret_set: boolean; events: string[]; branch_filter: string[]; active: boolean;
  consecutive_failures: number; disabled_reason: string; created_at: string; updated_at: string;
}

export interface Delivery {
  id: string; webhook_id: string; event_id: string; event_type: string; attempt: number;
  status: "pending" | "success" | "failed" | "retrying"; response_status: number; error: string; latency_ms: number;
  redelivery_of: string; next_attempt_at: string | null; created_at: string;
  request_headers?: Record<string, string>; request_body?: string;
  response_headers?: Record<string, string>; response_body_excerpt?: string;
}

/** Target formats offered in the format menu. */
export const FORMATS = ["json", "slack", "discord", "mattermost"] as const;

/** Event groups offered by the picker; "*" means everything. */
export const EVENT_GROUPS: { pattern: string; label: string }[] = [
  { pattern: "push", label: "Pushes" }, { pattern: "tag.*", label: "Tags created or deleted" },
  { pattern: "issue.*", label: "Issues" }, { pattern: "comment.*", label: "Comments" },
  { pattern: "pull.*", label: "Pull Requests" }, { pattern: "review.*", label: "Reviews" },
  { pattern: "release.*", label: "Releases" }, { pattern: "run.*", label: "Runs" }, { pattern: "job.*", label: "Jobs" }, { pattern: "repo.*", label: "Repository changes" },
];
