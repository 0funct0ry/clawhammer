/** Inline form error (red text, `role="alert"`); renders nothing when `message` is empty. */
export function FormError({ message }: { message?: string }) {
  if (!message) return null;
  return <p role="alert" style={{ margin: 0, color: "var(--destructive)", fontSize: 13 }}>{message}</p>;
}
