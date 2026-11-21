import { EmptyState } from "../components/EmptyState";

/** Mockup 404 page. `agentOff` adds the line explaining that agent pages are absent, not disabled. */
export function NotFound({ agentOff }: { agentOff?: boolean }) {
  return (
    <div className="page">
      <EmptyState title="404" hint={<>This page does not exist.</>} action={agentOff ? <p className="hint">Agent features are off on this instance, so their pages are absent rather than disabled.</p> : undefined} />
    </div>
  );
}
