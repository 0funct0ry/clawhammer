import type { HTMLAttributes } from "react";
import { cn } from "./cn";

export type BadgeVariant = "default" | "secondary" | "outline" | "success" | "destructive" | "warning" | "info" | "agent" | "lease";

const variants: Record<BadgeVariant, string> = {
  default: "bg-primary-soft text-primary border-transparent",
  secondary: "bg-secondary text-muted-foreground border-transparent",
  outline: "bg-transparent text-foreground border-border",
  success: "bg-success-soft text-success border-transparent",
  destructive: "bg-destructive-soft text-destructive border-transparent",
  warning: "bg-warning-soft text-warning border-transparent",
  info: "bg-info-soft text-info border-transparent",
  agent: "bg-agent-soft text-agent border-transparent",
  lease: "bg-lease-soft text-lease border-transparent",
};

/** Small pill for status and metadata. `variant` selects the semantic colour pair (soft background, strong text). */
export function Badge({ variant = "secondary", className, ...rest }: HTMLAttributes<HTMLSpanElement> & { variant?: BadgeVariant }) {
  return <span data-variant={variant} className={cn("inline-flex items-center gap-1 rounded-full border px-2 py-0.5 text-[11px] font-semibold leading-4", variants[variant], className)} {...rest} />;
}
