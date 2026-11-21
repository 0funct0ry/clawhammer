import type { ButtonHTMLAttributes, ReactNode } from "react";

export interface IconButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  /** Accessible name, also the hover title (mockup `.ib`). */
  label: string;
  /** Show the blue unread dot. */
  dot?: boolean;
  children: ReactNode;
}

/** 28px icon-only top-bar button (mockup `.ib`), with optional notification dot. */
export function IconButton({ label, dot, children, ...rest }: IconButtonProps) {
  return (
    <button type="button" className="ib" aria-label={label} title={label} {...rest}>
      {children}
      {dot && <span className="dot" data-testid="dot" />}
    </button>
  );
}
