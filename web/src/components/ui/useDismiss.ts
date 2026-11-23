import { useEffect, type RefObject } from "react";

/** Calls `onDismiss` on Escape or on a pointer-down outside every element in `refs`, while `active`. Shared by all popovers. */
export function useDismiss(refs: RefObject<HTMLElement | null>[], active: boolean, onDismiss: () => void) {
  useEffect(() => {
    if (!active) return;
    const key = (e: KeyboardEvent) => { if (e.key === "Escape") { e.stopPropagation(); onDismiss(); } };
    const down = (e: MouseEvent) => {
      if (refs.every((r) => !r.current || !r.current.contains(e.target as Node))) onDismiss();
    };
    document.addEventListener("keydown", key);
    document.addEventListener("mousedown", down);
    return () => { document.removeEventListener("keydown", key); document.removeEventListener("mousedown", down); };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [active, onDismiss]);
}
