import { render, screen } from "@testing-library/react";
import { Label } from "./Label";

it("colours a known label", () => {
  render(<Label name="bug" />);
  expect(screen.getByText("bug")).toHaveStyle({ color: "#C9473F" });
});
