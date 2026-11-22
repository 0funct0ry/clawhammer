import { ago, encodePath, humanSize, short } from "./browse";

it("formats sizes, ages and paths", () => {
  expect(humanSize(612)).toBe("612 B");
  expect(humanSize(1536)).toBe("1.5 KB");
  expect(short("abcdef1234567")).toBe("abcdef1");
  expect(encodePath("a b/c#d")).toBe("a%20b/c%23d");
  const now = Date.parse("2026-01-02T00:00:00Z");
  expect(ago("2026-01-01T00:00:00Z", now)).toBe("1 d ago");
  expect(ago("2026-01-01T23:59:50Z", now)).toBe("just now");
});
