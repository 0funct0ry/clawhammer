import type { CSSProperties, ReactNode } from "react";

/**
 * Mockup `.md` prose container. Pass `html` for server-rendered Markdown (goldmark output that
 * bluemonday has already sanitised, internal/render); `children` is for trusted React content such as
 * the mock screens. Never pass user-supplied HTML that did not come from the server renderer.
 */
export function Markdown({ children, html, style }: { children?: ReactNode; html?: string; style?: CSSProperties }) {
  if (html !== undefined) return <div className="md" style={style} dangerouslySetInnerHTML={{ __html: html }} />;
  return <div className="md" style={style}>{children}</div>;
}
