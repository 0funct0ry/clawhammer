import type { ReactNode } from "react";
import { Icon, type IconName } from "../../icons/Icon";
import { cn } from "./cn";

const styles = {
  info: ["border-info/30 bg-info-soft text-info", "info"],
  warning: ["border-warning/30 bg-warning-soft text-warning", "alert"],
  destructive: ["border-destructive/30 bg-destructive-soft text-destructive", "alert"],
  agent: ["border-agent/30 bg-agent-soft text-agent", "bot"],
} as const satisfies Record<string, readonly [string, IconName]>;

/** Inline message banner. `variant`: info, warning, destructive, agent. destructive uses role="alert"; others role="status". */
export function Alert({ variant = "info", title, children }: { variant?: keyof typeof styles; title?: string; children?: ReactNode }) {
  const [cls, icon] = styles[variant];
  return (
    <div role={variant === "destructive" ? "alert" : "status"} data-variant={variant} className={cn("flex gap-2.5 rounded-lg border px-3.5 py-3 text-[13px]", cls)}>
      <Icon name={icon} size={16} className="mt-0.5 flex-none" />
      <div className="text-foreground">
        {title && <div className="font-bold">{title}</div>}
        {children && <div className={title ? "text-muted-foreground" : ""}>{children}</div>}
      </div>
    </div>
  );
}
