import { cn } from "./cn";

const PALETTE = ["#635BFF", "#18874B", "#B4561F", "#0570DE", "#B8467A", "#288383"];
const colorFor = (s: string) => PALETTE[[...s].reduce((a, c) => a + c.charCodeAt(0), 0) % PALETTE.length];
const initials = (name: string, kind: string) => (kind === "agent" ? name.slice(0, 2) : name.split(/[\s._-]+/).filter(Boolean).map((w) => w[0]).slice(0, 2).join("")).toUpperCase() || "?";

/**
 * Initials avatar. `kind`: user (round, colour hashed from the name), agent (rounded square, agent colour), org (square-ish).
 * `size`: sm 18px, md 22px, lg 32px. Exposes `name` as the title/label. With `src` (an uploaded avatar URL) it shows the image instead of initials.
 */
export function Avatar({ name, kind = "user", size = "md", className, src }: { name: string; kind?: "user" | "agent" | "org"; size?: "sm" | "md" | "lg"; className?: string; src?: string }) {
  const dim = { sm: "size-[18px] text-[9px]", md: "size-[22px] text-[10px]", lg: "size-8 text-xs" }[size];
  if (src) {
    return <img src={src} alt={name} title={name} data-kind={kind} className={cn("inline-block flex-none object-cover", dim, kind === "user" ? "rounded-full" : "rounded-md", className)} />;
  }
  return (
    <span role="img" aria-label={name} title={name} data-kind={kind}
      className={cn("inline-grid flex-none place-items-center font-bold", kind === "agent" ? "text-agent-foreground" : "text-white", dim, kind === "user" ? "rounded-full" : kind === "agent" ? "rounded-[5px]" : "rounded-md", className)}
      style={{ background: kind === "agent" ? "var(--agent)" : colorFor(name) }}>
      {initials(name, kind)}
    </span>
  );
}
