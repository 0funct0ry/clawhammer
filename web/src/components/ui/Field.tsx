import { cloneElement, isValidElement, useId, type ReactElement, type ReactNode } from "react";

/**
 * Form field wrapper: label, control, help text and error. The control child receives id, aria-describedby
 * and aria-invalid automatically. The error is announced with role="alert".
 */
export function Field({ label, help, error, children }: { label: string; help?: ReactNode; error?: ReactNode; children: ReactElement<Record<string, unknown>> }) {
  const id = useId();
  const hid = `${id}-help`;
  const eid = `${id}-err`;
  const described = [help ? hid : "", error ? eid : ""].filter(Boolean).join(" ") || undefined;
  return (
    <div className="flex flex-col gap-1.5">
      <label htmlFor={id} className="text-xs font-semibold">{label}</label>
      {isValidElement(children) ? cloneElement(children, { id, "aria-describedby": described, "aria-invalid": error ? true : undefined }) : children}
      {help && <p id={hid} className="text-xs text-muted-foreground">{help}</p>}
      {error && <p id={eid} role="alert" className="text-xs text-destructive">{error}</p>}
    </div>
  );
}
