import type { InputHTMLAttributes } from "react";
import { cn } from "./cn";

export const fieldBase = "w-full rounded-md border border-input bg-card px-2.5 text-[13px] text-foreground placeholder:text-subtle transition-colors focus-visible:outline-2 focus-visible:outline-ring focus-visible:outline-offset-1 disabled:opacity-50 aria-[invalid=true]:border-destructive";

/** Single-line text input. Pass `aria-invalid` to show the error border. */
export function Input({ className, ...rest }: InputHTMLAttributes<HTMLInputElement>) {
  return <input className={cn(fieldBase, "h-8", className)} {...rest} />;
}
