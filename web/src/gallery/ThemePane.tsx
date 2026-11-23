import type { ReactNode } from "react";

/** Renders children with the tokens of one theme regardless of the page theme (tokens.css scopes them to [data-theme]). Used by the component gallery to show light and dark side by side. */
export function ThemePane({ theme, children }: { theme: "light" | "dark"; children: ReactNode }) {
  return (
    <section data-theme={theme} aria-label={`${theme} theme`} className="min-w-0 flex-1 rounded-lg border border-border bg-background p-5 text-foreground">
      <h2 className="mb-4 text-xs font-semibold uppercase tracking-wide text-subtle">{theme}</h2>
      {children}
    </section>
  );
}
