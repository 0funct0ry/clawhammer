import { render, screen } from "@testing-library/react";
import { Box } from "./Box";

it("renders header, right text and body", () => {
  const { container } = render(<Box title="Review queue" right="2">body</Box>);
  expect(container.querySelector(".box > header")).toHaveTextContent("Review queue");
  expect(screen.getByText("2")).toHaveClass("r");
  expect(screen.getByText("body")).toBeInTheDocument();
});
