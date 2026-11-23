/** The clawhammer mark from the mockup: steel handle, blue head, violet claw. */
export function Brand({ size = 22 }: { size?: number }) {
  return (
    <svg width={size} height={size} viewBox="0 0 24 24" aria-hidden="true">
      <path d="M4 20 L13 11" stroke="var(--muted-foreground)" strokeWidth="2.4" strokeLinecap="round" />
      <path d="M11 5.5h7.5a1.5 1.5 0 0 1 1.5 1.5v1.5H11z" fill="var(--primary)" />
      <path d="M11 5.5 C8 5.5 6 7.5 5.5 10 C7.5 8.5 9.2 8.4 11 8.5z" fill="var(--agent)" />
    </svg>
  );
}
