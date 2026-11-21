import { useCallback, useState } from "react";
import { applyTheme, getTheme, nextTheme, type ThemeChoice } from "./theme";

/** Current theme choice plus a `toggle()` that flips light/dark and applies it. */
export function useTheme(): [ThemeChoice, () => void] {
  const [t, setT] = useState<ThemeChoice>(getTheme);
  const toggle = useCallback(() => setT((cur) => { const n = nextTheme(cur); applyTheme(n); return n; }), []);
  return [t, toggle];
}
