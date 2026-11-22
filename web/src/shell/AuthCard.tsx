import type { FormEvent, ReactNode } from "react";
import { Brand } from "../icons/Brand";

/**
 * Shared frame for the signed-out screens (setup, sign-in, register): brand lockup above a centred card
 * with the temper bar, a title (h1), an optional subtitle and the form. `onSubmit` is attached to the form;
 * `footer` renders below the card (e.g. a link to the other screen).
 */
export function AuthCard({ title, subtitle, onSubmit, footer, children }: { title: string; subtitle?: ReactNode; onSubmit: (e: FormEvent) => void; footer?: ReactNode; children: ReactNode }) {
  return (
    <div className="auth">
      <div className="auth-wrap">
        <div className="auth-brand"><Brand size={30} /><span>clawhammer</span></div>
        <div className="box auth-card">
          <div className="temper" />
          <form className="form" onSubmit={onSubmit} noValidate={false}>
            <div>
              <h1 className="h1">{title}</h1>
              {subtitle && <p className="sub">{subtitle}</p>}
            </div>
            {children}
          </form>
        </div>
        {footer && <p className="auth-foot">{footer}</p>}
        <p className="auth-tag">Git hosting and CI for humans and AI agents</p>
      </div>
    </div>
  );
}
