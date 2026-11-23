import { cloneElement, useId, useState, type ReactElement } from "react";

/** Hover/focus tooltip. Wraps one focusable child; shows `text` in a role="tooltip" bubble, wired with aria-describedby. Esc hides it. */
export function Tooltip({ text, children }: { text: string; children: ReactElement<Record<string, unknown>> }) {
  const [show, setShow] = useState(false);
  const id = useId();
  return (
    <span className="relative inline-flex" onMouseEnter={() => setShow(true)} onMouseLeave={() => setShow(false)} onFocus={() => setShow(true)} onBlur={() => setShow(false)} onKeyDown={(e) => e.key === "Escape" && setShow(false)}>
      {cloneElement(children, { "aria-describedby": show ? id : undefined })}
      {show && <span id={id} role="tooltip" className="pointer-events-none absolute bottom-full left-1/2 z-50 mb-1.5 -translate-x-1/2 whitespace-nowrap rounded-md bg-foreground px-2 py-1 text-[11px] font-medium text-background shadow-md">{text}</span>}
    </span>
  );
}
