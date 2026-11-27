import type { ReactNode } from "react";

/** One settings row: label and help text on the left, the control (children) on the right. `htmlFor` ties the label to the control; stacks at narrow widths. */
export function FormRow({ label, help, htmlFor, children }: { label: string; help?: ReactNode; htmlFor?: string; children: ReactNode }) {
  return (
    <div className="grid gap-2 py-3 md:grid-cols-[minmax(0,1fr)_minmax(0,1.4fr)] md:gap-6">
      <div><label htmlFor={htmlFor} className="text-[13px] font-medium">{label}</label>{help && <p className="mt-0.5 text-xs text-muted-foreground">{help}</p>}</div>
      <div className="min-w-0">{children}</div>
    </div>
  );
}
