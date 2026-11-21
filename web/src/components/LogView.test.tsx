import { render, screen } from "@testing-library/react";
import { LogView } from "./LogView";

it("renders coloured lines and the streaming tail", () => {
  render(<LogView lines={[["step", "▸ unit tests"], ["e", "FAIL"]]} streaming />);
  expect(screen.getByText("FAIL")).toHaveClass("tx", "e");
  expect(screen.getByText("▸ unit tests")).toHaveClass("step");
  expect(screen.getByText(/streaming over SSE/)).toBeInTheDocument();
});
