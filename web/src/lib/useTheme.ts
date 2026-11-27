import { useCallback, useState } from "react";
import { api } from "./api";
import { sessionStore, setUser } from "./session";
import { applyTheme, getTheme, nextTheme, type ThemeChoice } from "./theme";

/** Current theme choice plus a `toggle()` that flips light/dark and applies it. */
export function useTheme(): [ThemeChoice, () => void] {
  const [t, setT] = useState<ThemeChoice>(getTheme);
  const toggle = useCallback(() => setT((cur) => { const n = nextTheme(cur); applyTheme(n); saveTheme(n); return n; }), []);
  return [t, toggle];
}

/** Stores the theme on the signed-in user's account so it follows them to other browsers (best effort; localStorage still applies when signed out). */
export function saveTheme(theme: ThemeChoice) {
  const u = sessionStore.get().user;
  if (!u) return;
  setUser({ ...u, theme });
  api("PUT", "/user/preferences", { theme, tab_size: u.tab_size || 4, diff_view: u.diff_view || "unified" }).catch(() => undefined);
}
