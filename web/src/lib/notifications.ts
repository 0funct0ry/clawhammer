import { useCallback, useEffect, useState } from "react";
import { api } from "./api";
import { useEvents, useStreamStatus } from "./useEvents";

/** One inbox row from GET /user/notifications. */
export interface Notification {
  id: string; repo: string; subject_kind: "issue" | "pull" | "run" | "repo" | "review"; subject_ref: string;
  reason: string; title: string; url: string; state: "unread" | "read" | "done"; pinned: boolean; actor: string;
  created_at: string; updated_at: string;
}

/** Human labels of the notification reasons, in settings order. */
export const REASON_LABELS: Record<string, string> = {
  mention: "You were mentioned", review_requested: "Review requested", assigned: "Assigned to you", author: "Activity on your Issue or Pull Request",
  participating: "Conversations you are in", subscribed: "Repositories you watch", check_failed: "Checks failed on your Pull Request",
  approval_requested: "Run waiting for your approval", transfer_requested: "Repository transfer requested", webhook_disabled: "Webhook disabled", mirror_failed: "Mirror failed", migration: "Migration finished",
};

/** The signed-in User's unread count, refreshed by Events while the stream is live and every 30 s otherwise. */
export function useUnreadCount(): { count: number; refresh: () => void } {
  const [count, setCount] = useState(0);
  const refresh = useCallback(() => { api<{ unread: number }>("GET", "/user/notifications/count").then((r) => setCount(r.unread), () => undefined); }, []);
  const status = useStreamStatus();
  useEffect(() => {
    refresh();
    if (status === "live") return; // live: refreshed by Events below
    const t = setInterval(refresh, 30000);
    return () => clearInterval(t);
  }, [refresh, status]);
  useEvents({ types: ["issue.*", "comment.*", "pull.*", "review.*", "run.completed", "run.queued", "repo.transfer_requested"] }, refresh, refresh);
  return { count, refresh };
}

/** Badge text: hidden at 0 (empty string), capped at 99+. */
export const badgeText = (n: number) => (n <= 0 ? "" : n > 99 ? "99+" : String(n));
