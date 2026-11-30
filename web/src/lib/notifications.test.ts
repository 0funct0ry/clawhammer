import { badgeText } from "./notifications";

it("hides the badge at 0 and caps at 99+", () => {
  expect(badgeText(0)).toBe("");
  expect(badgeText(7)).toBe("7");
  expect(badgeText(99)).toBe("99");
  expect(badgeText(100)).toBe("99+");
});
