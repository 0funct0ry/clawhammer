import { formatInZone } from "./schedules";

it("shows an instant in the entry's zone and falls back to UTC for unknown zones", () => {
  expect(formatInZone("2026-11-03T02:00:00Z", "UTC")).toContain("02:00");
  expect(formatInZone("2026-11-03T02:00:00Z", "Asia/Kolkata")).toContain("07:30");
  expect(formatInZone("2026-11-03T02:00:00Z", "Not/AZone")).toContain("02:00");
});
