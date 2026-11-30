import { formatBytes } from "./artifacts";

it("formats sizes", () => {
  expect(formatBytes(7)).toBe("7 B");
  expect(formatBytes(2048)).toBe("2 KiB");
  expect(formatBytes(1.5 * 1024 * 1024)).toBe("1.5 MiB");
  expect(formatBytes(30 * 1024 ** 3)).toBe("30 GiB");
});
