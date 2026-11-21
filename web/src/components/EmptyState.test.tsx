import { render, screen } from "@testing-library/react";
import { EmptyState } from "./EmptyState";

it("shows title, hint and action", () => {
  render(<EmptyState title="404" hint="This page does not exist." action={<button>Home</button>} />);
  expect(screen.getByText("404")).toBeInTheDocument();
  expect(screen.getByText("This page does not exist.")).toBeInTheDocument();
  expect(screen.getByRole("button", { name: "Home" })).toBeInTheDocument();
});
