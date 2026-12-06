import { useMeta } from "../../lib/useFetch";
import { useTheme } from "../../lib/useTheme";
import { Link } from "../../router/Link";

/** Page footer: version (from /meta), database and Runner state, docs, API, shortcuts and theme links, and (dev builds) the mockup's "All screens" gallery link. */
export function Footer() {
  const meta = useMeta();
  const [, toggleTheme] = useTheme();
  return (
    <footer className="border-t border-border px-4 py-4 text-xs text-muted-foreground sm:px-6">
      <div className="mx-auto flex w-full max-w-[1280px] flex-wrap items-center gap-x-4 gap-y-1">
        <span>clawhammer <span data-volatile>{meta.data?.version ?? ""}</span></span>
        <span>Runner: not connected</span>
        <span className="flex-1" />
        {import.meta.env.DEV && <Link to="/-/components">All screens</Link>}
        <button type="button" className="hover:text-foreground" onClick={() => window.dispatchEvent(new KeyboardEvent("keydown", { key: "?" }))}>Shortcuts</button>
        <button type="button" className="hover:text-foreground" onClick={toggleTheme}>Theme</button>
        <a href="https://clawhammer.dev/docs" target="_blank" rel="noreferrer">Docs</a>
        <a href="/api/v1/meta">API</a>
      </div>
    </footer>
  );
}
