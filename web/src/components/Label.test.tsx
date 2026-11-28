import { render, screen } from "@testing-library/react";
import { Label } from "./Label";

it("colours a label from its hex colour", () => {
  render(<Label name="bug" color="C9473F" />);
  expect(screen.getByText("bug")).toHaveStyle({ "--lc": "#C9473F" });
});

it("falls back to grey without a colour", () => {
  render(<Label name="misc" />);
  expect(screen.getByText("misc")).toHaveStyle({ "--lc": "#647081" });
});
