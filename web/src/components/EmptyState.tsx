import type { ReactNode } from "react";

/** Mockup `.empty` block: a title, a hint saying what to do next (SPEC §19.5), and an optional action. */
export function EmptyState({ title, hint, action }: { title: ReactNode; hint?: ReactNode; action?: ReactNode }) {
  return (
    <div className="empty">
      <h2 className="h1" style={{ justifyContent: "center" }}>{title}</h2>
      {hint && <p>{hint}</p>}
      {action}
    </div>
  );
}
