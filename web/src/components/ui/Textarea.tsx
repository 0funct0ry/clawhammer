import type { TextareaHTMLAttributes } from "react";
import { cn } from "./cn";
import { fieldBase } from "./Input";

/** Multi-line text input; vertically resizable, min height 72px. */
export function Textarea({ className, ...rest }: TextareaHTMLAttributes<HTMLTextAreaElement>) {
  return <textarea className={cn(fieldBase, "min-h-[72px] resize-y py-2", className)} {...rest} />;
}
