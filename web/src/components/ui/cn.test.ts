import { cn } from "./cn";

it("joins truthy parts only", () => {
  expect(cn("a", false, null, undefined, "b")).toBe("a b");
});
