import type { SVGProps } from "react";

/** Path data from the mockup's rail icon set (stroke 1.8, rounded joins). */
const paths = {
  home: "M3 11 12 4l9 7v9h-6v-6H9v6H3z",
  repo: "M5 4h11l3 3v13H5zM9 4v6l2-1.5L13 10V4",
  issues: "M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18zm0 7v4m0 3h.01",
  pulls: "M6 4v16M18 20v-9a3 3 0 0 0-3-3h-4m2-3-3 3 3 3",
  runs: "M7 5v14l11-7z",
  agents: "M5 8h14v11H5zM12 4v4M9 13h.01M15 13h.01",
  leases: "M8 11V8a4 4 0 1 1 8 0v3M6 11h12v9H6z",
  releases: "M4 12V4h8l8 8-8 8zM8 8h.01",
  admin: "M12 3l8 3v6c0 5-3.5 8-8 9-4.5-1-8-4-8-9V6z",
  branch: "M6 4v12M18 8a3 3 0 1 1 0-.01M6 19a3 3 0 1 1 0-.01M6 16c0-5 12-3 12-8",
  plan: "M5 4h14v16H5zM9 9h6M9 13h6M9 17h3",
  chevron: "m6 9 6 6 6-6",
  user: "M12 4a4 4 0 1 0 0 8 4 4 0 0 0 0-8zM4 20a8 8 0 0 1 16 0",
  org: "M4 20V8l8-5 8 5v12M9 20v-6h6v6",
  keyboard: "M3 7h18v10H3zM7 11h.01M11 11h.01M15 11h.01M7 14h10",
  moon: "M12 3a9 9 0 1 0 9 9 7 7 0 0 1-9-9z",
  signout: "M10 4H5v16h5M15 8l4 4-4 4M19 12H9",
  plus: "M12 5v14M5 12h14",
  search: "M11 4a7 7 0 1 0 0 14 7 7 0 0 0 0-14zM20 20l-3.5-3.5",
  link: "M10 14a4 4 0 0 0 5.7 0l3-3a4 4 0 0 0-5.7-5.7l-1 1M14 10a4 4 0 0 0-5.7 0l-3 3a4 4 0 0 0 5.7 5.7l1-1",
  robot: "M5 8h14v11H5zM12 4v4M9 13h.01M15 13h.01",
} as const;

export type IconName = keyof typeof paths;

/** Inline stroke icon from the mockup set. `size` in px (default 15). Decorative unless `aria-label` is passed. */
export function Icon({ name, size = 15, strokeWidth = 1.8, ...rest }: { name: IconName; size?: number } & Omit<SVGProps<SVGSVGElement>, "name">) {
  return (
    <svg width={size} height={size} viewBox="0 0 24 24" aria-hidden={rest["aria-label"] ? undefined : true} {...rest}>
      <path d={paths[name]} fill="none" stroke="currentColor" strokeWidth={strokeWidth} strokeLinejoin="round" strokeLinecap="round" />
    </svg>
  );
}
