/**
 * Inline stroke icon set (lucide-style, from MOCKUP.html). Static markup, no dependency.
 * Props: `name` (IconName), `size` px (default 15), `strokeWidth` (default 1.75). Decorative unless `aria-label` is passed.
 * Legacy rail names (issues, pulls, runs ...) are aliases of the new names.
 */
import type { SVGProps } from "react";

const icons = {
  home: "<path d=\"m3 10 9-7 9 7v10a1 1 0 0 1-1 1h-5v-7H9v7H4a1 1 0 0 1-1-1z\"/>",
  repo: "<path d=\"M4 19.5V5a2 2 0 0 1 2-2h13v15H6.5A2.5 2.5 0 0 0 4 20.5 2.5 2.5 0 0 0 6.5 23H19v-5\"/>",
  book: "<path d=\"M2 4h6a4 4 0 0 1 4 4v13a3 3 0 0 0-3-3H2zM22 4h-6a4 4 0 0 0-4 4v13a3 3 0 0 1 3-3h7z\"/>",
  issue: "<circle cx=\"12\" cy=\"12\" r=\"9\"/><circle cx=\"12\" cy=\"12\" r=\"1.5\" fill=\"currentColor\"/>",
  issueClosed: "<circle cx=\"12\" cy=\"12\" r=\"9\"/><path d=\"m8.5 12 2.5 2.5 4.5-5\"/>",
  pr: "<circle cx=\"6\" cy=\"6\" r=\"2.5\"/><circle cx=\"6\" cy=\"18\" r=\"2.5\"/><circle cx=\"18\" cy=\"18\" r=\"2.5\"/><path d=\"M6 8.5v7M18 15.5V9a3 3 0 0 0-3-3h-4\"/><path d=\"m13 3.5-2.5 2.5L13 8.5\"/>",
  merge: "<circle cx=\"6\" cy=\"6\" r=\"2.5\"/><circle cx=\"6\" cy=\"18\" r=\"2.5\"/><circle cx=\"18\" cy=\"12\" r=\"2.5\"/><path d=\"M6 8.5v7M6 8.5a6 6 0 0 0 6 3.5h3.5\"/>",
  play: "<circle cx=\"12\" cy=\"12\" r=\"9\"/><path d=\"m10 8.5 5 3.5-5 3.5z\" fill=\"currentColor\"/>",
  tag: "<path d=\"M3 12V3h9l9 9-9 9z\"/><circle cx=\"7.5\" cy=\"7.5\" r=\"1.3\" fill=\"currentColor\"/>",
  branch: "<circle cx=\"6\" cy=\"5\" r=\"2.5\"/><circle cx=\"6\" cy=\"19\" r=\"2.5\"/><circle cx=\"18\" cy=\"7\" r=\"2.5\"/><path d=\"M6 7.5v9M18 9.5c0 4.5-12 3-12 7\"/>",
  commit: "<circle cx=\"12\" cy=\"12\" r=\"3.5\"/><path d=\"M2 12h6.5M15.5 12H22\"/>",
  activity: "<path d=\"M22 12h-4l-3 9L9 3l-3 9H2\"/>",
  settings: "<path d=\"M12 15a3 3 0 1 0 0-6 3 3 0 0 0 0 6z\"/><path d=\"M19.4 15a1.6 1.6 0 0 0 .3 1.8l.1.1a2 2 0 1 1-2.8 2.8l-.1-.1a1.6 1.6 0 0 0-1.8-.3 1.6 1.6 0 0 0-1 1.5V21a2 2 0 1 1-4 0v-.1a1.6 1.6 0 0 0-1-1.5 1.6 1.6 0 0 0-1.8.3l-.1.1a2 2 0 1 1-2.8-2.8l.1-.1a1.6 1.6 0 0 0 .3-1.8 1.6 1.6 0 0 0-1.5-1H3a2 2 0 1 1 0-4h.1a1.6 1.6 0 0 0 1.5-1 1.6 1.6 0 0 0-.3-1.8l-.1-.1a2 2 0 1 1 2.8-2.8l.1.1a1.6 1.6 0 0 0 1.8.3H9a1.6 1.6 0 0 0 1-1.5V3a2 2 0 1 1 4 0v.1a1.6 1.6 0 0 0 1 1.5 1.6 1.6 0 0 0 1.8-.3l.1-.1a2 2 0 1 1 2.8 2.8l-.1.1a1.6 1.6 0 0 0-.3 1.8V9a1.6 1.6 0 0 0 1.5 1H21a2 2 0 1 1 0 4h-.1a1.6 1.6 0 0 0-1.5 1z\"/>",
  eye: "<path d=\"M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7S2 12 2 12z\"/><circle cx=\"12\" cy=\"12\" r=\"3\"/>",
  star: "<path d=\"m12 2.5 2.9 6 6.6.9-4.8 4.6 1.2 6.5L12 17.4l-5.9 3.1 1.2-6.5L2.5 9.4l6.6-.9z\"/>",
  fork: "<circle cx=\"6\" cy=\"5\" r=\"2.5\"/><circle cx=\"18\" cy=\"5\" r=\"2.5\"/><circle cx=\"12\" cy=\"19\" r=\"2.5\"/><path d=\"M6 7.5v1a3 3 0 0 0 3 3h6a3 3 0 0 0 3-3v-1M12 11.5v5\"/>",
  bell: "<path d=\"M6 8a6 6 0 1 1 12 0c0 7 3 9 3 9H3s3-2 3-9M10.3 21a1.9 1.9 0 0 0 3.4 0\"/>",
  plus: "<path d=\"M12 5v14M5 12h14\"/>",
  search: "<circle cx=\"11\" cy=\"11\" r=\"7\"/><path d=\"m20 20-3.5-3.5\"/>",
  file: "<path d=\"M14 3H6a1 1 0 0 0-1 1v16a1 1 0 0 0 1 1h12a1 1 0 0 0 1-1V8z\"/><path d=\"M14 3v5h5\"/>",
  folder: "<path d=\"M3 6a1 1 0 0 1 1-1h5l2 2h9a1 1 0 0 1 1 1v10a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1z\" fill=\"currentColor\" fill-opacity=\".18\"/>",
  code: "<path d=\"m16 18 6-6-6-6M8 6l-6 6 6 6\"/>",
  copy: "<rect x=\"9\" y=\"9\" width=\"12\" height=\"12\" rx=\"1.5\"/><path d=\"M5 15H4a1 1 0 0 1-1-1V4a1 1 0 0 1 1-1h10a1 1 0 0 1 1 1v1\"/>",
  download: "<path d=\"M12 3v12m-5-5 5 5 5-5M4 21h16\"/>",
  upload: "<path d=\"M12 21V9m-5 5 5-5 5 5M4 3h16\"/>",
  pencil: "<path d=\"M4 20h4L19 9l-4-4L4 16z\"/><path d=\"m13.5 6.5 4 4\"/>",
  trash: "<path d=\"M3 6h18M8 6V4h8v2M6 6l1 14h10l1-14\"/>",
  lock: "<rect x=\"4\" y=\"11\" width=\"16\" height=\"10\" rx=\"1.5\"/><path d=\"M8 11V7a4 4 0 0 1 8 0v4\"/>",
  shield: "<path d=\"M12 3 4 6v6c0 5 3.5 8 8 9 4.5-1 8-4 8-9V6z\"/>",
  key: "<circle cx=\"8\" cy=\"15\" r=\"4\"/><path d=\"m10.8 12.2 9.2-9.2M17 6l3 3M14 9l2 2\"/>",
  users: "<circle cx=\"9\" cy=\"8\" r=\"3.5\"/><path d=\"M2.5 20a6.5 6.5 0 0 1 13 0M16 4.2a3.5 3.5 0 0 1 0 7.6M18 14a6 6 0 0 1 3.5 6\"/>",
  user: "<circle cx=\"12\" cy=\"8\" r=\"4\"/><path d=\"M4 21a8 8 0 0 1 16 0\"/>",
  org: "<rect x=\"3\" y=\"3\" width=\"18\" height=\"18\" rx=\"2\"/><path d=\"M3 9h18M9 21V9\"/>",
  bot: "<rect x=\"4\" y=\"8\" width=\"16\" height=\"12\" rx=\"2.5\"/><path d=\"M12 4v4M9 13v1M15 13v1M2 14h2M20 14h2\"/>",
  lease: "<circle cx=\"12\" cy=\"13\" r=\"8\"/><path d=\"M12 9v4l2.5 2.5M9 2h6\"/>",
  globe: "<circle cx=\"12\" cy=\"12\" r=\"9\"/><path d=\"M3 12h18M12 3a14 14 0 0 1 0 18M12 3a14 14 0 0 0 0 18\"/>",
  map: "<path d=\"M12 21s-7-5.5-7-11a7 7 0 0 1 14 0c0 5.5-7 11-7 11z\"/><circle cx=\"12\" cy=\"10\" r=\"2.5\"/>",
  mail: "<rect x=\"3\" y=\"5\" width=\"18\" height=\"14\" rx=\"1.5\"/><path d=\"m3 7 9 6 9-6\"/>",
  cal: "<rect x=\"3\" y=\"5\" width=\"18\" height=\"16\" rx=\"1.5\"/><path d=\"M3 10h18M8 3v4M16 3v4\"/>",
  check: "<path d=\"m4.5 12.5 5 5 10-11\"/>",
  x: "<path d=\"M6 6l12 12M18 6 6 18\"/>",
  dots: "<circle cx=\"5\" cy=\"12\" r=\"1.2\" fill=\"currentColor\"/><circle cx=\"12\" cy=\"12\" r=\"1.2\" fill=\"currentColor\"/><circle cx=\"19\" cy=\"12\" r=\"1.2\" fill=\"currentColor\"/>",
  chevDown: "<path d=\"m6 9 6 6 6-6\"/>",
  chevRight: "<path d=\"m9 6 6 6-6 6\"/>",
  rss: "<path d=\"M4 11a9 9 0 0 1 9 9M4 4a16 16 0 0 1 16 16\"/><circle cx=\"5\" cy=\"19\" r=\"1.2\" fill=\"currentColor\"/>",
  moon: "<path d=\"M21 13A9 9 0 1 1 11 3a7 7 0 0 0 10 10z\"/>",
  logout: "<path d=\"M9 21H5a1 1 0 0 1-1-1V4a1 1 0 0 1 1-1h4M16 17l5-5-5-5M21 12H9\"/>",
  keyboard: "<rect x=\"2\" y=\"6\" width=\"20\" height=\"12\" rx=\"1.5\"/><path d=\"M6 10h.01M10 10h.01M14 10h.01M18 10h.01M7 14h10\"/>",
  smile: "<circle cx=\"12\" cy=\"12\" r=\"9\"/><path d=\"M8.5 14.5a4.5 4.5 0 0 0 7 0M9 9.5h.01M15 9.5h.01\"/>",
  link: "<path d=\"M10 14a4.5 4.5 0 0 0 6.4 0l3-3a4.5 4.5 0 0 0-6.4-6.4l-1 1M14 10a4.5 4.5 0 0 0-6.4 0l-3 3a4.5 4.5 0 0 0 6.4 6.4l1-1\"/>",
  bold: "<path d=\"M7 4h6a4 4 0 0 1 0 8H7zM7 12h7a4 4 0 0 1 0 8H7z\"/>",
  italic: "<path d=\"M19 4h-9M14 20H5M15 4 9 20\"/>",
  heading: "<path d=\"M6 4v16M18 4v16M6 12h12\"/>",
  quote: "<path d=\"M5 10h4v7H4v-4a6 6 0 0 1 3-5M15 10h4v7h-5v-4a6 6 0 0 1 3-5\"/>",
  list: "<path d=\"M9 6h12M9 12h12M9 18h12M4 6h.01M4 12h.01M4 18h.01\"/>",
  listChecks: "<path d=\"m3 6 1.5 1.5L7 5M3 13l1.5 1.5L7 12M11 6h10M11 13h10M11 19h10\"/>",
  at: "<circle cx=\"12\" cy=\"12\" r=\"4\"/><path d=\"M16 8v5a3 3 0 0 0 6 0v-1a10 10 0 1 0-4 8\"/>",
  paperclip: "<path d=\"m21 11-8.5 8.5a5 5 0 0 1-7-7L14 4a3.3 3.3 0 0 1 4.7 4.7L10 17.4a1.7 1.7 0 0 1-2.4-2.4l8-8\"/>",
  diff: "<path d=\"M12 3v14M5 10h14M5 21h14\"/>",
  filter: "<path d=\"M3 5h18l-7 8v6l-4 2v-8z\"/>",
  sort: "<path d=\"M7 4v16M3 16l4 4 4-4M17 20V4M13 8l4-4 4 4\"/>",
  clock: "<circle cx=\"12\" cy=\"12\" r=\"9\"/><path d=\"M12 7v5l3 3\"/>",
  hash: "<path d=\"M5 9h15M4 15h15M10 3 8 21M16 3l-2 18\"/>",
  server: "<rect x=\"3\" y=\"4\" width=\"18\" height=\"7\" rx=\"1.5\"/><rect x=\"3\" y=\"13\" width=\"18\" height=\"7\" rx=\"1.5\"/><path d=\"M7 7.5h.01M7 16.5h.01\"/>",
  database: "<ellipse cx=\"12\" cy=\"5\" rx=\"8\" ry=\"3\"/><path d=\"M4 5v14c0 1.7 3.6 3 8 3s8-1.3 8-3V5M4 12c0 1.7 3.6 3 8 3s8-1.3 8-3\"/>",
  webhook: "<path d=\"M18 16.98h-5.99c-1.1 0-1.95.94-2.48 1.9A4 4 0 0 1 2 17c.01-.7.2-1.4.57-2M6 17l3.13-5.78c.53-.97.1-2.18-.5-3.1a4 4 0 1 1 6.89-4.06M12 6l3.13 5.73C15.66 12.7 16.9 13 18 13a4 4 0 0 1 0 8\"/>",
  pipeline: "<rect x=\"3\" y=\"3\" width=\"6\" height=\"6\" rx=\"1\"/><rect x=\"15\" y=\"15\" width=\"6\" height=\"6\" rx=\"1\"/><path d=\"M6 9v3a3 3 0 0 0 3 3h6\"/>",
  mirror: "<path d=\"M4 7h13l-3-3M20 17H7l3 3\"/>",
  zap: "<path d=\"M13 2 4 14h7l-1 8 9-12h-7z\"/>",
  explore: "<circle cx=\"12\" cy=\"12\" r=\"9\"/><path d=\"m15.5 8.5-2 5-5 2 2-5z\"/>",
  milestone: "<path d=\"M12 3v18M12 4h7l-2 3 2 3h-7\"/>",
  sparkle: "<path d=\"M12 3v4M12 17v4M3 12h4M17 12h4M6 6l2.5 2.5M15.5 15.5 18 18M6 18l2.5-2.5M15.5 8.5 18 6\"/>",
  grip: "<circle cx=\"9\" cy=\"6\" r=\"1\" fill=\"currentColor\"/><circle cx=\"15\" cy=\"6\" r=\"1\" fill=\"currentColor\"/><circle cx=\"9\" cy=\"12\" r=\"1\" fill=\"currentColor\"/><circle cx=\"15\" cy=\"12\" r=\"1\" fill=\"currentColor\"/><circle cx=\"9\" cy=\"18\" r=\"1\" fill=\"currentColor\"/><circle cx=\"15\" cy=\"18\" r=\"1\" fill=\"currentColor\"/>",
  info: "<circle cx=\"12\" cy=\"12\" r=\"9\"/><path d=\"M12 11v6M12 7.5h.01\"/>",
  alert: "<path d=\"M12 3 2 20h20zM12 10v4M12 17h.01\"/>",
  package: "<path d=\"m12 3 8 4.5v9L12 21l-8-4.5v-9zM4 7.5l8 4.5 8-4.5M12 12v9\"/>",
  history: "<path d=\"M3 12a9 9 0 1 0 3-6.7L3 8M3 3v5h5M12 7v5l3 2\"/>",
  maximize: "<path d=\"M15 3h6v6M9 21H3v-6M21 3l-7 7M3 21l7-7\"/>",
  wrap: "<path d=\"M3 6h18M3 12h15a3 3 0 0 1 0 6h-4m2-2-2 2 2 2M3 18h7\"/>",
  send: "<path d=\"m22 2-7 20-4-9-9-4z\"/><path d=\"M22 2 11 13\"/>",
  terminal: "<path d=\"m4 17 6-5-6-5M12 19h8\"/>",
} as const;

const aliases = {
  issues: "issue",
  pulls: "pr",
  runs: "play",
  agents: "bot",
  leases: "lease",
  releases: "tag",
  admin: "shield",
  plan: "file",
  chevron: "chevDown",
  signout: "logout",
  robot: "bot",
} as const;

export type IconName = keyof typeof icons | keyof typeof aliases;
export const iconNames = [...Object.keys(icons), ...Object.keys(aliases)] as IconName[];

export function Icon({ name, size = 15, strokeWidth = 1.75, ...rest }: { name: IconName; size?: number } & Omit<SVGProps<SVGSVGElement>, "name">) {
  const key = (name in aliases ? aliases[name as keyof typeof aliases] : name) as keyof typeof icons;
  return (
    <svg
      width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor"
      strokeWidth={strokeWidth} strokeLinejoin="round" strokeLinecap="round"
      aria-hidden={rest["aria-label"] ? undefined : true} role={rest["aria-label"] ? "img" : undefined} {...rest}
      dangerouslySetInnerHTML={{ __html: icons[key] }}
    />
  );
}
