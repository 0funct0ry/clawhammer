/** One registered `on.schedule` entry (GET /repos/{o}/{r}/pipelines/{stem}/schedules). */
export interface ScheduleJson {
  index: number; cron: string; timezone: string; branch: string; next_at?: string; last_fired_at?: string; last_run_number?: number;
}

/** Formats an instant in an IANA zone ("Mon 3 Nov, 02:00 UTC"); falls back to UTC for an unknown zone name. */
export function formatInZone(iso: string, zone: string): string {
  const opts: Intl.DateTimeFormatOptions = { weekday: "short", day: "numeric", month: "short", hour: "2-digit", minute: "2-digit", hour12: false, timeZoneName: "short" };
  try {
    return new Intl.DateTimeFormat("en-GB", { ...opts, timeZone: zone }).format(new Date(iso));
  } catch {
    return new Intl.DateTimeFormat("en-GB", { ...opts, timeZone: "UTC" }).format(new Date(iso));
  }
}
