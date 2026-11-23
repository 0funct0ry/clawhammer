import { Avatar } from "./Avatar";

/** Overlapping avatars; shows up to `max` (default 4) and a "+N" chip for the rest. */
export function AvatarStack({ people, max = 4 }: { people: { name: string; kind?: "user" | "agent" | "org" }[]; max?: number }) {
  const shown = people.slice(0, max);
  const rest = people.length - shown.length;
  return (
    <span className="inline-flex items-center [&>*:not(:first-child)]:-ml-1.5 [&>*]:ring-2 [&>*]:ring-card">
      {shown.map((p) => <Avatar key={p.name} name={p.name} kind={p.kind} size="sm" />)}
      {rest > 0 && <span className="inline-grid size-[18px] place-items-center rounded-full bg-muted text-[9px] font-bold text-muted-foreground">+{rest}</span>}
    </span>
  );
}
