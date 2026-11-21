/** Mockup `.gauge` bar. `value/max` sets the width; `warn` (>70%) and `danger` (>95%) colour it unless `color` is given. */
export function Gauge({ value, max, color, thresholds }: { value: number; max: number; color?: string; thresholds?: boolean }) {
  const r = max ? value / max : 0;
  const cls = thresholds ? (r > 0.95 ? "x" : r > 0.7 ? "w" : "") : "";
  return (
    <div className="gauge" role="meter" aria-valuenow={value} aria-valuemax={max}>
      <i className={cls} style={{ width: `${Math.min(100, r * 100)}%`, ...(color ? { background: color } : {}) }} />
    </div>
  );
}
