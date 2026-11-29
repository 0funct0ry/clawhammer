import { Fragment, type CSSProperties } from "react";
import { parseAnsi } from "../lib/ansi";

/**
 * Renders one log line: ANSI SGR colours and styles become inline-styled spans, every other escape is dropped.
 * Text always goes through React text nodes (never innerHTML). `mark` highlights case-insensitive matches of a search term.
 */
export function AnsiText({ text, mark }: { text: string; mark?: string }) {
  const q = mark?.toLowerCase();
  return (
    <>
      {parseAnsi(text).map((s, i) => {
        const style: CSSProperties = {
          color: s.fg, backgroundColor: s.bg, fontWeight: s.bold ? 700 : undefined, opacity: s.dim ? 0.65 : undefined,
          fontStyle: s.italic ? "italic" : undefined, textDecoration: s.underline ? "underline" : undefined,
        };
        return <span key={i} style={style}>{q ? highlight(s.text, q) : s.text}</span>;
      })}
    </>
  );
}

function highlight(text: string, q: string) {
  const lower = text.toLowerCase();
  const parts: React.ReactNode[] = [];
  let at = 0;
  for (let i = lower.indexOf(q); i >= 0 && q; i = lower.indexOf(q, at)) {
    parts.push(<Fragment key={i}>{text.slice(at, i)}<mark>{text.slice(i, i + q.length)}</mark></Fragment>);
    at = i + q.length;
  }
  parts.push(text.slice(at));
  return parts;
}
