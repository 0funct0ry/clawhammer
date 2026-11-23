import type { Status } from "../lib/types";

/** 15px status glyph from the mockup (`st()`): ok, err, run (spinning), warn, q, skip, open, pr, draft. */
export function StatusIcon({ s }: { s: Status }) {
  return (
    <svg className="st" viewBox="0 0 16 16" role="img" aria-label={s}>
      {s === "ok" && <><circle cx="8" cy="8" r="7" fill="var(--success)" /><path d="m4.8 8.2 2.1 2.1 4.3-4.6" fill="none" stroke="#fff" strokeWidth="1.8" /></>}
      {s === "err" && <><circle cx="8" cy="8" r="7" fill="var(--destructive)" /><path d="m5.5 5.5 5 5m0-5-5 5" stroke="#fff" strokeWidth="1.8" /></>}
      {s === "run" && <><circle cx="8" cy="8" r="6" fill="none" stroke="var(--warning-soft)" strokeWidth="2.6" /><path d="M8 2a6 6 0 0 1 6 6" fill="none" stroke="var(--warning)" strokeWidth="2.6"><animateTransform attributeName="transform" type="rotate" from="0 8 8" to="360 8 8" dur="1s" repeatCount="indefinite" /></path></>}
      {s === "warn" && <><circle cx="8" cy="8" r="7" fill="var(--warning)" /><path d="M8 4.2v4.6M8 11.2v.6" stroke="#fff" strokeWidth="1.9" strokeLinecap="round" /></>}
      {s === "q" && <circle cx="8" cy="8" r="6" fill="none" stroke="var(--subtle)" strokeWidth="1.6" strokeDasharray="2.5 2.5" />}
      {s === "skip" && <><circle cx="8" cy="8" r="6" fill="none" stroke="var(--subtle)" strokeWidth="1.6" /><path d="M5 11 11 5" stroke="var(--subtle)" strokeWidth="1.6" /></>}
      {s === "open" && <><circle cx="8" cy="8" r="6.2" fill="none" stroke="var(--success)" strokeWidth="1.8" /><circle cx="8" cy="8" r="1.6" fill="var(--success)" /></>}
      {s === "pr" && <><circle cx="4.5" cy="3.5" r="1.8" fill="none" stroke="var(--success)" strokeWidth="1.5" /><circle cx="4.5" cy="12.5" r="1.8" fill="none" stroke="var(--success)" strokeWidth="1.5" /><circle cx="11.5" cy="12.5" r="1.8" fill="none" stroke="var(--success)" strokeWidth="1.5" /><path d="M4.5 5.3v5.4M11.5 10.7V6.5a2 2 0 0 0-2-2H7.5" fill="none" stroke="var(--success)" strokeWidth="1.5" /></>}
      {s === "draft" && <><circle cx="4.5" cy="3.5" r="1.8" fill="none" stroke="var(--subtle)" strokeWidth="1.5" /><circle cx="4.5" cy="12.5" r="1.8" fill="none" stroke="var(--subtle)" strokeWidth="1.5" /><path d="M4.5 5.3v5.4M11.5 12v-1M11.5 8V7M11.5 4.5v-1" stroke="var(--subtle)" strokeWidth="1.5" /></>}
    </svg>
  );
}
