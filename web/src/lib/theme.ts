export type ThemeChoice = "system" | "light" | "dark";
const KEY = "cwh-theme";

export function getTheme(): ThemeChoice {
  try {
    const v = localStorage.getItem(KEY);
    if (v === "light" || v === "dark") return v;
  } catch { /* storage unavailable */ }
  return "system";
}

const systemDark = () => typeof matchMedia === "function" && matchMedia("(prefers-color-scheme: dark)").matches;

/** The theme actually shown: an explicit choice, or the OS preference for "system". */
export function effectiveTheme(t: ThemeChoice): "light" | "dark" {
  return t === "system" ? (systemDark() ? "dark" : "light") : t;
}

/** Apply a theme choice to <html data-theme>; "system" removes the override. */
export function applyTheme(t: ThemeChoice) {
  const el = document.documentElement;
  if (t === "system") el.removeAttribute("data-theme");
  else el.setAttribute("data-theme", t);
  try { t === "system" ? localStorage.removeItem(KEY) : localStorage.setItem(KEY, t); } catch { /* ignore */ }
}

/** As in the mockup: switch to the opposite of what is shown now. */
export function nextTheme(t: ThemeChoice): ThemeChoice {
  return effectiveTheme(t) === "dark" ? "light" : "dark";
}
