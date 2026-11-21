import { render, screen } from "@testing-library/react";
import { Gauge } from "./Gauge";

it("sets width and threshold class", () => {
  render(<Gauge value={96} max={100} thresholds />);
  const bar = screen.getByRole("meter").firstElementChild as HTMLElement;
  expect(bar).toHaveClass("x");
  expect(bar.style.width).toBe("96%");
});
