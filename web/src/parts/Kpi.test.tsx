import { render, screen } from "@testing-library/react";
import { Kpi } from "./Kpi";

it("shows the value and caption, a dash while unknown", () => {
  const { rerender } = render(<Kpi label="Assigned Issues" value={4} />);
  expect(screen.getByText("4")).toBeInTheDocument();
  rerender(<Kpi label="Assigned Issues" value={undefined} />);
  expect(screen.getByText("–")).toBeInTheDocument();
  expect(screen.getByText("Assigned Issues")).toBeInTheDocument();
});
