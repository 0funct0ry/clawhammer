import { greeting } from "./greeting";

it("formats like the mockup", () => {
  const g = greeting(new Date(2026, 10, 21, 15, 0));
  expect(g.hello).toBe("Good afternoon");
  expect(g.date).toBe("Saturday, 21 November");
});
