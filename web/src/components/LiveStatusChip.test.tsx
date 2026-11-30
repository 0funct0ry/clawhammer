import { render, screen } from "@testing-library/react";
import { LiveStatusChip } from "./LiveStatusChip";

it("shows the paused chip outside a provider (no stream means polling)", () => {
  render(<LiveStatusChip />);
  expect(screen.getByRole("status")).toHaveTextContent("Live updates paused");
});
