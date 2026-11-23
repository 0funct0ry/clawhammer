import { render, screen } from "@testing-library/react";
import { PullChecks } from "./PullChecks";

it("explains that no checks have run yet", () => {
  render(<PullChecks />);
  expect(screen.getByText(/No checks have run/)).toBeInTheDocument();
});
