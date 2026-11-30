import { ago } from "./runners";

it("formats last-seen times", () => {
  const now = Date.parse("2026-01-01T12:00:00Z");
  expect(ago(undefined, now)).toBe("never");
  expect(ago("2026-01-01T11:59:55Z", now)).toBe("5 s ago");
  expect(ago("2026-01-01T11:57:00Z", now)).toBe("3 min ago");
  expect(ago("2026-01-01T10:00:00Z", now)).toBe("2 h ago");
  expect(ago("2025-12-28T12:00:00Z", now)).toBe("4 d ago");
});
