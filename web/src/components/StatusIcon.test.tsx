import { render, screen } from "@testing-library/react";
import { StatusIcon } from "./StatusIcon";

it("labels each status", () => {
  render(<><StatusIcon s="ok" /><StatusIcon s="run" /></>);
  expect(screen.getByRole("img", { name: "ok" })).toHaveClass("st");
  expect(screen.getByRole("img", { name: "run" }).querySelector("animateTransform")).not.toBeNull();
});
