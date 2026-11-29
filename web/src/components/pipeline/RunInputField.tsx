import { Field } from "../ui/Field";
import { Input } from "../ui/Input";
import { Select } from "../ui/Select";
import { Switch } from "../ui/Switch";

export interface ManualInput { type: string; default?: unknown; options?: string[]; required?: boolean; description?: string }

/**
 * One manual-trigger input of the Run Pipeline dialog, by type: string → text box, number → number box, bool → switch,
 * choice → Tailwind select. Required inputs are marked; the description is the help text. The value is always a string
 * (the server coerces it), bool is "true" or "false".
 */
export function RunInputField({ name, spec, value, onChange, error }: { name: string; spec: ManualInput; value: string; onChange: (v: string) => void; error?: string }) {
  const label = spec.required ? `${name} *` : name;
  if (spec.type === "bool") {
    return (
      <Field label={label} help={spec.description} error={error}>
        <div><Switch label={name} checked={value === "true"} onChange={(v) => onChange(v ? "true" : "false")} /></div>
      </Field>
    );
  }
  if (spec.type === "choice") {
    return (
      <Field label={label} help={spec.description} error={error}>
        <div><Select label={name} value={value} onChange={onChange} options={(spec.options ?? []).map((o) => ({ value: o, label: o }))} placeholder="Choose…" /></div>
      </Field>
    );
  }
  return (
    <Field label={label} help={spec.description} error={error}>
      <Input type={spec.type === "number" ? "number" : "text"} value={value} onChange={(e) => onChange(e.target.value)} required={spec.required} />
    </Field>
  );
}
