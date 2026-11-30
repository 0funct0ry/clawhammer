import { EVENT_TYPES } from "./eventTypes";

/** The Event envelope delivered by GET /api/v1/events. */
export interface Envelope { id: string; type: string; at: string; owner: string; repo?: string; actor: { slug: string; kind: string }; url?: string; data: Record<string, unknown> }

/** What a subscriber wants: type globs ("run.*", "push", "*") and optionally one Repository ("owner/name"). */
export interface Interest { types: string[]; repo?: string }

/** Connection state: `live` (stream open), `connecting`, `paused` (fell back to polling) or `idle` (closed while the tab is hidden). */
export type StreamStatus = "connecting" | "live" | "paused" | "idle";

/** The subset of EventSource the client uses (so tests can fake it). */
export interface SourceLike { onopen: (() => void) | null; onerror: (() => void) | null; addEventListener(t: string, f: (e: { data: string; lastEventId?: string }) => void): void; close(): void }

export interface Callbacks { event: (e: Envelope) => void; reset: () => void }

const matches = (i: Interest, e: Envelope) =>
  (i.repo === undefined || i.repo === e.repo) && i.types.some((p) => p === "*" || p === e.type || (p.endsWith("*") && e.type.startsWith(p.slice(0, -1))));

/**
 * One shared connection per tab: opens a single stream whose filter is the union of every subscriber's interest and fans
 * events out client-side. Reconnects with exponential backoff (1 s → 30 s, jittered) resending the last event id; after
 * 3 failed attempts the status becomes `paused` (consumers poll instead) while retries continue. The stream closes when the tab
 * has been hidden for over 60 s and resumes, with replay, when it is shown again. `reset` frames and every re-open tell subscribers to refetch.
 */
export class EventStreamClient {
  status: StreamStatus = "connecting";
  private subs = new Map<number, { i: Interest; cb: Callbacks }>();
  private nextId = 1;
  private src: SourceLike | null = null;
  private lastId = "";
  private fails = 0;
  private timer: ReturnType<typeof setTimeout> | undefined;
  private hideTimer: ReturnType<typeof setTimeout> | undefined;
  private listeners = new Set<() => void>();
  private opened = false;
  private url = "";

  constructor(private make: (url: string) => SourceLike, private random: () => number = Math.random) {}

  onStatus(f: () => void) { this.listeners.add(f); return () => { this.listeners.delete(f); }; }
  private set(s: StreamStatus) { if (s !== this.status) { this.status = s; this.listeners.forEach((f) => f()); } }

  /** Registers a subscriber; the returned function removes it. The stream (re)opens when the union filter changes. */
  subscribe(i: Interest, cb: Callbacks): () => void {
    const id = this.nextId++;
    this.subs.set(id, { i, cb });
    this.refresh();
    return () => { this.subs.delete(id); this.refresh(); };
  }

  private filterURL(): string {
    const all = [...this.subs.values()];
    if (all.length === 0) return "";
    const q = new URLSearchParams();
    if (!all.some((s) => s.i.types.includes("*"))) q.set("types", [...new Set(all.flatMap((s) => s.i.types))].sort().join(","));
    const repos = all.map((s) => s.i.repo);
    if (!repos.includes(undefined)) for (const r of [...new Set(repos)].sort()) q.append("repo", r as string);
    return "/api/v1/events?" + q.toString();
  }

  private refresh() {
    const u = this.filterURL();
    if (u === this.url) return;
    this.url = u;
    this.close();
    if (u && !document.hidden) this.open();
  }

  private open() {
    if (!this.url) return;
    this.set(this.fails >= 3 ? "paused" : "connecting");
    const q = this.url.includes("?") ? "&" : "?";
    const src = this.make(this.url + (this.lastId ? `${q}last_event_id=${encodeURIComponent(this.lastId)}` : ""));
    this.src = src;
    src.onopen = () => {
      this.fails = 0;
      this.set("live");
      if (this.opened) this.subs.forEach((s) => s.cb.reset()); // catch up on anything the replay window cannot cover
      this.opened = true;
    };
    src.onerror = () => {
      src.close();
      if (this.src === src) this.src = null;
      this.fails++;
      if (this.fails >= 3) this.set("paused");
      const base = Math.min(30000, 1000 * 2 ** Math.min(this.fails - 1, 5));
      this.timer = setTimeout(() => { this.timer = undefined; if (!document.hidden) this.open(); }, base * (0.75 + this.random() * 0.5));
    };
    for (const t of EVENT_TYPES) {
      src.addEventListener(t, (m) => {
        if (m.lastEventId) this.lastId = m.lastEventId;
        let env: Envelope;
        try { env = JSON.parse(m.data) as Envelope; } catch { return; }
        if (!m.lastEventId) this.lastId = env.id;
        this.subs.forEach((s) => { if (matches(s.i, env)) s.cb.event(env); });
      });
    }
    src.addEventListener("reset", () => this.subs.forEach((s) => s.cb.reset()));
  }

  private close() {
    clearTimeout(this.timer); this.timer = undefined;
    this.src?.close(); this.src = null;
  }

  /** Call on `visibilitychange`: closes after 60 s hidden, reopens (with replay) when shown. */
  visibility(hidden: boolean) {
    clearTimeout(this.hideTimer);
    if (hidden) {
      this.hideTimer = setTimeout(() => { this.close(); this.set("idle"); }, 60000);
    } else if (!this.src && this.url && !this.timer) {
      this.open();
    }
  }

  /** Stops everything (provider unmount). */
  destroy() { clearTimeout(this.hideTimer); this.close(); this.subs.clear(); }
}
