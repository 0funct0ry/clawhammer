import { render, screen } from "@testing-library/react";
import { Label } from "./Label";

it("renders the name and tints from color", () => {
  render(<Label color="#ff0000">bug</Label>);
  const el = screen.getByText("bug");
  expect(el).toHaveStyle({ color: "#ff0000" });
  expect(el.getAttribute("style")).toContain("color-mix");
});
