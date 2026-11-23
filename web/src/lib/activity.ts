/** GET /repos/{o}/{r}/activity?period= (M10.4). */
export type ActivityPeriod = "day" | "week" | "month" | "year";

export interface ActivityDoc {
  period: ActivityPeriod;
  since: string;
  branch: string;
  commits: number;
  authors: number;
  daily: { date: string; commits: number }[];
  contributors: { name: string; email: string; commits: number }[];
  frequency: { week: string; commits: number }[];
  pulls_merged: number;
  pulls_opened: number;
  issues_closed: number;
  issues_opened: number;
  summary: string;
}
