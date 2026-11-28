/** The clawhammer mark from the mockup: a bolt on a rounded square in the foreground colour. `size` is the square's side in px (default 24). */
export function Brand({ size = 24 }: { size?: number }) {
  return (
    <span aria-hidden="true" className="mark" style={{ width: size, height: size }}>
      <svg viewBox="0 0 24 24" width={Math.round(size * 0.58)} height={Math.round(size * 0.58)} fill="none" stroke="currentColor" strokeWidth="2.4" strokeLinejoin="round"><path d="M5 4h9l-3 5h7L8 20l3-7H6z" /></svg>
    </span>
  );
}
