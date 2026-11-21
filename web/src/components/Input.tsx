import type { InputHTMLAttributes } from "react";

/** Mockup `.input` text field; forwards native input props. */
export function Input({ className = "", ...rest }: InputHTMLAttributes<HTMLInputElement>) {
  return <input className={`input ${className}`} {...rest} />;
}
