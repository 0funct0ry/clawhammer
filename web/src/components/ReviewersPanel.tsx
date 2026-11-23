import type { Person } from "../lib/issues";
import type { OwnedFile, ReviewOverview } from "../lib/reviews";
import { Avatar } from "./Avatar";
import { AssigneeMenu } from "./AssigneeMenu";
import { Button } from "./Button";
import { Chip } from "./Chip";
import { ReviewStateChip } from "./ReviewStateChip";

/**
 * Reviewers and Code owners sections of the Pull Request sidebar. Each reviewer shows their current
 * verdict (Approved, Changes requested, Commented) or "requested"; reviewers who already reviewed get
 * a "Re-request review" button. The picker requests or withdraws reviewers; owners listed from
 * CODEOWNERS show which changed files they own. Controls appear only when `canRequest`.
 */
export function ReviewersPanel({ overview, people, canRequest, onRequest, onRemove }: {
  overview: ReviewOverview; people: Person[]; canRequest: boolean; onRequest: (slug: string) => void; onRemove: (slug: string) => void;
}) {
  const requested = new Set(overview.requests.map((r) => r.reviewer.slug));
  const verdicts = overview.verdicts.filter((v) => !requested.has(v.reviewer.slug));
  const owners = new Map<string, OwnedFile[]>();
  overview.owners.forEach((f) => f.owners.forEach((o) => owners.set(o, [...(owners.get(o) ?? []), f])));
  return (
    <>
      <section><h5>Reviewers</h5>
        {verdicts.map((v) => (
          <div key={v.reviewer.id} className="row" style={{ marginBottom: 4 }}>
            <Avatar who={v.reviewer.slug} sm /> {v.reviewer.slug} <ReviewStateChip state={v.state} />
            {canRequest && <Button sm aria-label={`Re-request review from ${v.reviewer.slug}`} onClick={() => onRequest(v.reviewer.slug)}>↻ Re-request</Button>}
          </div>
        ))}
        {overview.requests.map((r) => (
          <div key={r.reviewer.id} className="row" style={{ marginBottom: 4 }}>
            <Avatar who={r.reviewer.slug} sm /> {r.reviewer.slug} <Chip tone="straw">requested</Chip>
            {r.source === "codeowners" && <Chip title="Requested because of CODEOWNERS">owner</Chip>}
            {canRequest && <button type="button" className="linklike" aria-label={`Remove review request for ${r.reviewer.slug}`} onClick={() => onRemove(r.reviewer.slug)}>✕</button>}
          </div>
        ))}
        {!verdicts.length && !overview.requests.length && <span className="hint">No reviews yet</span>}
        {canRequest && <div style={{ marginTop: 6 }}>
          <AssigneeMenu people={people} selected={[...requested]} label="Request review" onToggle={(s) => (requested.has(s) ? onRemove(s) : onRequest(s))} />
        </div>}
      </section>
      {owners.size > 0 && (
        <section><h5>Code owners</h5>
          {[...owners].map(([o, files]) => <div key={o}><code>@{o}</code> <span className="hint">{files.length} file{files.length === 1 ? "" : "s"}</span></div>)}
        </section>
      )}
    </>
  );
}
