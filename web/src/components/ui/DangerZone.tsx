import { useState, type ReactNode } from "react";
import { Button } from "./Button";
import { Card } from "./Card";
import { Dialog } from "./Dialog";

export type DangerAction = { id: string; title: string; help?: ReactNode; button: string; confirmName: string; confirmLabel?: string; onConfirm: () => void; disabled?: boolean };

/**
 * Destructive-actions card with one row per action. Each row's button opens a typed-name confirm Dialog
 * (the user must type `confirmName`); `onConfirm` runs only then, and the dialog closes afterwards.
 */
export function DangerZone({ actions, title = "Danger zone" }: { actions: DangerAction[]; title?: string }) {
  const [open, setOpen] = useState<string | null>(null);
  const cur = actions.find((a) => a.id === open);
  return (
    <Card className="border-destructive">
      <h3 className="border-b border-destructive/40 px-4 py-2.5 text-sm text-destructive">{title}</h3>
      <ul className="divide-y divide-border">
        {actions.map((a) => (
          <li key={a.id} className="flex items-center justify-between gap-3 px-4 py-3">
            <div><div className="text-[13px] font-medium">{a.title}</div>{a.help && <div className="text-xs text-muted-foreground">{a.help}</div>}</div>
            <Button variant="outline" disabled={a.disabled} onClick={() => setOpen(a.id)}>{a.button}</Button>
          </li>
        ))}
      </ul>
      {cur && <Dialog key={cur.id} open title={cur.title} description={cur.help} onClose={() => setOpen(null)} confirmName={cur.confirmName}
        confirmLabel={cur.confirmLabel ?? cur.button} onConfirm={() => { cur.onConfirm(); setOpen(null); }} />}
    </Card>
  );
}
