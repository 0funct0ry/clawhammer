/** Event types the server emits (mirrors `event.Emitted` in internal/event); named SSE frames need one listener each. */
export const EVENT_TYPES = [
  "repo.created", "repo.updated", "repo.deleted", "repo.archived", "repo.unarchived", "repo.transfer_requested", "repo.transfer_accepted", "repo.transfer_rejected",
  "push", "tag.created", "tag.deleted",
  "issue.opened", "issue.edited", "issue.closed", "issue.reopened", "issue.labeled", "issue.assigned", "issue.deleted",
  "comment.created", "comment.edited", "comment.deleted",
  "pull.opened", "pull.updated", "pull.ready", "pull.draft", "pull.merged", "pull.closed", "pull.reopened", "pull.review_requested",
  "review.submitted", "review.dismissed", "review_thread.resolved",
  "release.published",
  "lease.claimed", "lease.renewed", "lease.released", "lease.expired", "lease.broken",
  "plan.proposed", "plan.decided", "trajectory.attached",
  "run.queued", "run.started", "run.completed", "job.started", "job.completed",
] as const;
