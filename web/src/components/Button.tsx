import type { ButtonHTMLAttributes } from "react";

export interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  /** `pri` blue primary, `ok` green merge button, default neutral (mockup `.btn`). */
  variant?: "default" | "pri" | "ok";
  sm?: boolean;
}

/** Mockup `.btn`: neutral, primary (`pri`) or merge-green (`ok`); `sm` is the compact size. */
export function Button({ variant = "default", sm, className = "", type = "button", ...rest }: ButtonProps) {
  const cls = ["btn", variant !== "default" && variant, sm && "sm", className].filter(Boolean).join(" ");
  return <button type={type} className={cls} {...rest} />;
}
