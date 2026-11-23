import { render, screen } from "@testing-library/react";
import { CardAction } from "./CardAction";

it("renders children and merges className", () => {
  render(<CardAction className="extra">hello</CardAction>);
  const el = screen.getByText("hello");
  expect(el).toHaveClass("extra");
  expect(el).toHaveAttribute("data-slot", "CardAction");
});
