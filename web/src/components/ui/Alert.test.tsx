import { render, screen } from "@testing-library/react";
import { Alert } from "./Alert";

it.each(["info", "warning", "agent"] as const)("%s is a status", (v) => {
  render(<Alert variant={v} title="T">body</Alert>);
  expect(screen.getByRole("status")).toHaveAttribute("data-variant", v);
  expect(screen.getByText("body")).toBeInTheDocument();
});
it("destructive is an alert", () => {
  render(<Alert variant="destructive" title="Boom" />);
  expect(screen.getByRole("alert")).toHaveTextContent("Boom");
});
