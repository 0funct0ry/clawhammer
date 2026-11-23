import type { ReactNode } from "react";
import { Icon, type IconName } from "../../icons/Icon";

/** Centred empty placeholder: icon, title, description and an optional action. Used wherever a back end has no data yet. */
export function EmptyState({ icon = "info", title, description, action }: { icon?: IconName; title: string; description?: ReactNode; action?: ReactNode }) {
  return (
    <div className="flex flex-col items-center gap-1.5 px-6 py-10 text-center text-[13px] text-muted-foreground">
      <span className="mb-1 grid size-10 place-items-center rounded-full bg-muted"><Icon name={icon} size={20} /></span>
      <b className="text-sm text-foreground">{title}</b>
      {description && <div>{description}</div>}
      {action && <div className="mt-3">{action}</div>}
    </div>
  );
}
