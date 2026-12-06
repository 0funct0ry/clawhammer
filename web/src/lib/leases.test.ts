import { formatLeft, isActive, msLeft, targetLabel, type Lease } from "./leases";

const l = (over: Partial<Lease> = {}): Lease => ({ id: "1", repo_id: "r", holder_id: "h", holder: "scout", target_kind: "issue", target: "42", acquired_at: "2026-01-01T00:00:00Z", expires_at: "2026-01-01T00:30:00Z", renew_count: 0, ...over });
const t0 = Date.parse("2026-01-01T00:00:00Z");

it("formats the remaining time", () => {
  expect(formatLeft(18 * 60_000)).toBe("18 m left");
  expect(formatLeft(42_000)).toBe("42 s left");
  expect(formatLeft(2 * 3600_000 + 5 * 60_000)).toBe("2 h 5 m left");
  expect(formatLeft(3600_000)).toBe("1 h left");
  expect(formatLeft(0)).toBe("expired");
  expect(formatLeft(-5)).toBe("expired");
});

it("is active until released or expired", () => {
  expect(isActive(l(), t0)).toBe(true);
  expect(isActive(l(), t0 + 31 * 60_000)).toBe(false);
  expect(isActive(l({ released_at: "2026-01-01T00:01:00Z" }), t0)).toBe(false);
  expect(msLeft(l(), t0)).toBe(30 * 60_000);
});

it("labels targets", () => {
  expect(targetLabel(l())).toBe("#42");
  expect(targetLabel(l({ target_kind: "path", target: "src/**" }))).toBe("src/**");
});
