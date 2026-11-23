import type { FormEvent, ReactNode } from "react";
import { Badge } from "../components/ui/Badge";
import { Card } from "../components/ui/Card";
import { Brand } from "../icons/Brand";

/**
 * Shared frame for the signed-out screens (setup, sign-in, register): grid background, brand lockup above a centred
 * 400 px Card with an optional `badge` (e.g. "Step 1 of 1"), a title (h1), optional subtitle and the form.
 * `onSubmit` is attached to the form; `footer` renders below the card (e.g. a link to the other screen).
 */
export function AuthCard({ title, subtitle, badge, onSubmit, footer, children }: { title: string; subtitle?: ReactNode; badge?: string; onSubmit: (e: FormEvent) => void; footer?: ReactNode; children: ReactNode }) {
  return (
    <div className="auth gridband">
      <div className="auth-wrap">
        <div className="auth-brand"><Brand size={30} /><span>clawhammer</span></div>
        <Card className="p-7">
          <form className="grid gap-4" onSubmit={onSubmit}>
            <div>
              {badge && <Badge variant="info" className="mb-2">{badge}</Badge>}
              <h1 className="m-0 text-[21px] font-bold tracking-tight">{title}</h1>
              {subtitle && <p className="mb-0 mt-1.5 text-[13.5px] text-muted-foreground">{subtitle}</p>}
            </div>
            {children}
          </form>
        </Card>
        {footer && <p className="auth-foot">{footer}</p>}
        <p className="auth-tag">Git hosting and CI for humans and AI agents</p>
      </div>
    </div>
  );
}
