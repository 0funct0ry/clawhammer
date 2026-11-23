import { render, screen } from "@testing-library/react";
import { Separator } from "./Separator";

it("defaults to horizontal", () => {
  render(<Separator />);
  expect(screen.getByRole("separator")).toHaveAttribute("aria-orientation", "horizontal");
});
it("supports vertical", () => {
  render(<Separator orientation="vertical" />);
  expect(screen.getByRole("separator")).toHaveAttribute("aria-orientation", "vertical");
});
