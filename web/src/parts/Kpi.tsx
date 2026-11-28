/** One dashboard KPI: a big number (or "–" while loading) over a caption, without a box. `tone` colours the number (ok = green, agent = violet). */
export function Kpi({ label, value, tone }: { label: string; value: number | string | undefined; tone?: "ok" | "agent" }) {
  const color = tone === "ok" ? "text-success" : tone === "agent" ? "text-agent" : "";
  return (
    <div>
      <b className={`block text-[22px] font-bold tracking-[-0.03em] ${color}`}>{value ?? "–"}</b>
      <span className="text-xs text-muted-foreground">{label}</span>
    </div>
  );
}
