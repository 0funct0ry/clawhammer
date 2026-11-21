import { render, screen } from "@testing-library/react";
import { Kbd } from "./Kbd";

it("renders a kbd element with mockup class", () => {
  render(<Kbd>g i</Kbd>);
  expect(screen.getByText("g i").tagName).toBe("KBD");
  expect(screen.getByText("g i")).toHaveClass("kbd");
});
