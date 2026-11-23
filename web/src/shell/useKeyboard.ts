import { useEffect, useRef } from "react";
import { toast } from "../components/toastBus";
import { isTyping } from "../lib/useKey";

export interface KeyHandlers {
  palette: () => void;
  help: () => void;
  close: () => void;
  go: (k: string) => void;
  fileFinder: () => void;
  refSwitcher: () => void;
}

/**
 * Global keyboard map (SPEC §19.4, mockup behaviour): ⌘K and `/` palette, `?`
 * sheet, Esc, `g <x>` jumps, j/k/o over `#main [data-row]` with a `.sel`
 * outline, `c` new Issue on an Issues list, `x` select the row, `f` follow log, `t` file finder, `w` ref switcher.
 */
export function useKeyboard(h: KeyHandlers, path: string) {
  const ref = useRef(h);
  ref.current = h;
  const sel = useRef(-1);
  useEffect(() => { sel.current = -1; }, [path]);
  useEffect(() => {
    let g = 0;
    const on = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "k") { e.preventDefault(); ref.current.palette(); return; }
      if (e.key === "Escape") { ref.current.close(); return; }
      if (e.metaKey || e.ctrlKey || e.altKey || isTyping(e.target) || (e.target as HTMLElement)?.tagName === "SELECT") return;
      if (e.key === "/") { e.preventDefault(); ref.current.palette(); return; }
      if (e.key === "?") { ref.current.help(); return; }
      if (g && Date.now() - g < 900) { g = 0; ref.current.go(e.key); return; }
      g = 0;
      if (e.key === "g") { g = Date.now(); return; }
      const rows = [...document.querySelectorAll<HTMLElement>("#main [data-row]")];
      if ((e.key === "j" || e.key === "k") && rows.length) {
        rows.forEach((r) => r.classList.remove("sel"));
        sel.current = e.key === "j" ? Math.min(sel.current + 1, rows.length - 1) : Math.max(sel.current - 1, 0);
        rows[sel.current].classList.add("sel");
        rows[sel.current].scrollIntoView?.({ block: "nearest" });
        return;
      }
      if ((e.key === "o" || e.key === "Enter") && rows[sel.current]) { rows[sel.current].click(); return; }
      if (e.key === "c") {
        if (/^\/[^/]+\/[^/]+\/issues(\/)?$/.test(location.pathname)) window.dispatchEvent(new Event("cwh:new-issue"));
        else if (/^\/[^/]+\/[^/]+\/pulls(\/)?$/.test(location.pathname)) window.dispatchEvent(new Event("cwh:new-pull"));
        else toast("Create: Issue, Pull Request, Repository, Organization");
        return;
      }
      if (e.key === "x" && rows[sel.current]) {
        const r = rows[sel.current];
        const box = r.querySelector<HTMLElement>("[data-select]");
        if (box) box.click(); // list rows with a checkbox own their selection state
        else r.setAttribute("aria-selected", r.getAttribute("aria-selected") === "true" ? "false" : "true");
        return;
      }
      if (e.key === "t") { ref.current.fileFinder(); return; }
      if (e.key === "w") { ref.current.refSwitcher(); return; }
      if (e.key === "f") {
        const b = document.getElementById("logbox");
        if (b) { b.scrollTop = b.scrollHeight; toast("Following log"); }
      }
    };
    window.addEventListener("keydown", on);
    return () => window.removeEventListener("keydown", on);
  }, []);
}
