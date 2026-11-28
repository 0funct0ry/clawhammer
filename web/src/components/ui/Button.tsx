import type { ButtonHTMLAttributes } from "react";
import { cn } from "./cn";

export type ButtonVariant = "default" | "secondary" | "outline" | "ghost" | "destructive" | "destructive-outline" | "success" | "agent" | "link";
export type ButtonSize = "xs" | "sm" | "default" | "lg" | "icon";

const variants: Record<ButtonVariant, string> = {
  default: "bg-primary text-primary-foreground hover:bg-primary-hover",
  secondary: "bg-secondary text-secondary-foreground hover:bg-accent",
  outline: "border border-input bg-card text-foreground hover:bg-accent",
  ghost: "text-foreground hover:bg-accent",
  destructive: "bg-destructive text-destructive-foreground hover:opacity-90",
  "destructive-outline": "border border-destructive text-destructive bg-card hover:bg-destructive-soft",
  success: "bg-success text-success-foreground hover:opacity-90",
  agent: "bg-agent text-agent-foreground hover:opacity-90",
  link: "text-primary underline-offset-2 hover:underline",
};
const sizes: Record<ButtonSize, string> = {
  xs: "h-6 px-2 text-[11px]",
  sm: "h-7 px-2.5 text-xs",
  default: "h-8 px-3 text-[13px]",
  lg: "h-10 px-5 text-sm",
  icon: "h-8 w-8 p-0",
};

/**
 * Button. `variant` picks the colour treatment, `size` the height, and `loading` shows a spinner,
 * sets aria-busy and disables clicks. Focus ring comes from the global :focus-visible rule.
 */
export function Button({ variant = "default", size = "default", loading = false, className, children, disabled, type = "button", ...rest }: ButtonHTMLAttributes<HTMLButtonElement> & { variant?: ButtonVariant; size?: ButtonSize; loading?: boolean }) {
  return (
    <button
      type={type}
      disabled={disabled || loading}
      aria-busy={loading || undefined}
      className={cn("inline-flex items-center justify-center gap-1.5 rounded-md font-semibold whitespace-nowrap transition-colors disabled:opacity-50 disabled:pointer-events-none cursor-pointer", variants[variant], sizes[size], className)}
      {...rest}
    >
      {loading && <span aria-hidden className="size-3 animate-spin rounded-full border-2 border-current border-t-transparent" />}
      {children}
    </button>
  );
}
