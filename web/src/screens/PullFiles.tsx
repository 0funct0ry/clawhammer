import { useEffect, useMemo, useState } from "react";
import { BatchApplyBar } from "../components/BatchApplyBar";
import { DiffFiles, type DiffReview } from "../components/DiffFiles";
import type { Anchor } from "../components/FileDiffView";
import { InlineComposer } from "../components/InlineComposer";
import { PullFileTree } from "../components/PullFileTree";
import { ReviewPopover } from "../components/ReviewPopover";
import { Button } from "../components/ui/Button";
import { ReviewThread } from "../components/ReviewThread";
import { toast } from "../components/toastBus";
import { api } from "../lib/api";
import type { CompareDoc } from "../lib/browse";
import { errorText } from "../lib/errorText";
import { groupThreads, pendingCount, type ReviewOverview } from "../lib/reviews";
import type { User } from "../lib/session";

/**
 * Files changed tab of a Pull Request: a file tree on the left (toggle in the sticky toolbar) and the diff on the right with Unified/Split,
 * Hide whitespace, a "N / M viewed" counter and `[` / `]` to step between files. Viewed marks are stored per user and head commit
 * (GET/PUT/DELETE /pulls/{n}/viewed). Withheld large diffs load one file at a time from GET /pulls/{n}/compare?path=.
 *
 * Code review: click a line number (Shift-click extends to a range; Enter on the focused number works
 * too) to open the inline composer, buffer comments into your pending review, then the "Review changes" popover
 * to submit Comment / Approve / Request changes. Suggestions can be applied one by one or queued and
 * committed as a single commit. Owners come from CODEOWNERS. `onChange` reloads the page data.
 */
export function PullFiles({ url, compare, owner, repo, overview, user, authorSlug, canWrite, onChange }: {
  url: string; compare: CompareDoc; owner: string; repo: string; overview?: ReviewOverview; user?: User; authorSlug?: string; canWrite?: boolean; onChange?: () => void;
}) {
  const [ws, setWs] = useState(false);
  const [composer, setComposer] = useState<(Anchor & { path: string }) | null>(null);
  const [batch, setBatch] = useState<string[]>([]);
  const [busy, setBusy] = useState(false);
  const [tree, setTree] = useState(true);
  const [viewed, setViewed] = useState<string[]>([]);
  useEffect(() => {
    if (!user) return;
    api<{ viewed: string[] }>("GET", `${url}/viewed`).then((r) => setViewed(r.viewed)).catch(() => {});
  }, [url, user]);
  const markViewed = (path: string, v: boolean) => {
    setViewed((x) => (v ? [...x, path] : x.filter((p) => p !== path)));
    api<{ viewed: string[] }>(v ? "PUT" : "DELETE", `${url}/viewed`, { path }).then((r) => setViewed(r.viewed)).catch(() => setViewed((x) => (v ? x.filter((p) => p !== path) : [...x, path])));
  };
  const threads = useMemo(() => groupThreads(overview?.comments ?? []), [overview]);
  const owners = useMemo(() => Object.fromEntries((overview?.owners ?? []).map((f) => [f.path, f.owners])), [overview]);
  const mine = pendingCount((overview?.comments ?? []).filter((c) => c.author.slug === user?.username));
  const own = !!user && user.username === authorSlug;
  const run = async (fn: () => Promise<unknown>, ok?: string) => {
    try { await fn(); if (ok) toast(ok); onChange?.(); } catch (e) { toast(errorText(e), "error"); throw e; }
  };
  const swallow = (p: Promise<unknown>) => { p.catch(() => {}); };

  const review: DiffReview | undefined = overview && user ? {
    owners, threads,
    composer,
    onLineClick: (path, line, side, shift) => setComposer((c) => {
      if (shift && c && c.path === path && c.side === side) return { path, side, line: Math.max(c.line, line), start: Math.min(c.start ?? c.line, line) };
      return { path, side, line };
    }),
    renderComposer: (a, selected) => (
      <InlineComposer owner={owner} repo={repo} label={`${a.path}:${a.start ? `${a.start}-` : ""}${a.line}`} initial={selected.join("\n")} onCancel={() => setComposer(null)}
        onSubmit={async (body, single) => {
          await run(() => api("POST", `${url}/review-comments`, { path: a.path, side: a.side, line: a.line, start_line: a.start ?? 0, body, single }), single ? "Comment added" : "Added to your review");
          setComposer(null);
        }} />
    ),
    renderThread: (t, original) => (
      <ReviewThread thread={t} owner={owner} repo={repo} signedIn canApply={!!canWrite || own} batch={batch.includes(t.root.id)} original={original}
        onReply={(body) => run(() => api("POST", `${url}/review-comments`, { reply_to: t.root.id, body }))}
        onResolve={(resolved) => swallow(run(() => api("PUT", `${url}/review-comments/${t.root.id}/resolve`, { resolved })))}
        onApply={() => swallow(run(() => api("POST", `${url}/suggestions/apply`, { comments: [t.root.id] }), "Suggestion committed"))}
        onToggleBatch={() => setBatch((b) => (b.includes(t.root.id) ? b.filter((x) => x !== t.root.id) : [...b, t.root.id]))}
        onDelete={(id) => swallow(run(() => api("DELETE", `${url}/review-comments/${id}`), "Comment deleted"))} />
    ),
  } : undefined;

  const toolbar = user && overview ? (
    <ReviewPopover owner={owner} repo={repo} pending={mine} own={own} onSubmit={async (state, body) => { await run(() => api("POST", `${url}/reviews`, { state, body }), "Review submitted"); }} />
  ) : null;
  const lead = <Button size="sm" variant="outline" aria-pressed={tree} aria-label="Toggle file tree" onClick={() => setTree((t) => !t)}>Files</Button>;

  return (
    <div style={{ display: "grid", gridTemplateColumns: tree ? "minmax(180px, 260px) 1fr" : "1fr", gap: 14, alignItems: "start" }}>
      {tree && <div style={{ position: "sticky", top: "calc(var(--topbar-h, 52px) + 8px)" }}><PullFileTree files={compare.files} owners={owners} /></div>}
      <div>
        <BatchApplyBar count={batch.length} busy={busy} onClear={() => setBatch([])}
          onApply={() => { setBusy(true); swallow(run(() => api("POST", `${url}/suggestions/apply`, { comments: batch }), "Suggestions committed").then(() => setBatch([])).finally(() => setBusy(false))); }} />
        <DiffFiles files={compare.files} ignoreWs={ws} onIgnoreWs={setWs} review={review} toolbar={toolbar} lead={lead} viewedPaths={user ? viewed : undefined} onViewedChange={markViewed}
          loadFile={async (p) => (await api<CompareDoc>("GET", `${url}/compare?path=${encodeURIComponent(p)}${ws ? "&ignore_ws=1" : ""}`)).files.find((f) => f.path === p)} />
      </div>
    </div>
  );
}
