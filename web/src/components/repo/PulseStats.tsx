import { Icon, type IconName } from "../../icons/Icon";
import type { ActivityDoc } from "../../lib/activity";
import { Card } from "../ui/Card";

/** The four Pulse stat cards: active (opened) and merged Pull Requests, opened and closed Issues. */
export function PulseStats({ doc }: { doc: ActivityDoc }) {
  const cards: [string, number, IconName, string][] = [
    ["Active Pull Requests", doc.pulls_opened, "pr", "text-success"],
    ["Merged Pull Requests", doc.pulls_merged, "merge", ""],
    ["Opened Issues", doc.issues_opened, "issue", "text-success"],
    ["Closed Issues", doc.issues_closed, "issueClosed", ""],
  ];
  return (
    <div className="grid grid-cols-2 gap-3 lg:grid-cols-4">
      {cards.map(([k, v, ic, c]) => (
        <Card key={k} className="p-4">
          <div className="flex items-center gap-1.5 text-xs text-muted-foreground"><Icon name={ic} size={14} />{k}</div>
          <div className={`mt-1 text-2xl font-bold ${c}`}>{v}</div>
        </Card>
      ))}
    </div>
  );
}
