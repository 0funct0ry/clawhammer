import { render, screen } from "@testing-library/react";
import { Chip } from "./Chip";

it("renders tone class and title", () => {
  render(<Chip tone="violet" title="agent">scout</Chip>);
  expect(screen.getByTitle("agent")).toHaveClass("chip", "violet");
});
