import { render, screen } from "@testing-library/react";
import { EmptyState } from "./EmptyState";

it("renders title, description and action", () => {
  render(<EmptyState title="No runs yet" description="Runs appear here" action={<button>New</button>} />);
  expect(screen.getByText("No runs yet")).toBeInTheDocument();
  expect(screen.getByText("Runs appear here")).toBeInTheDocument();
  expect(screen.getByRole("button", { name: "New" })).toBeInTheDocument();
});
