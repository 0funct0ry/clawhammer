import { render, screen } from "@testing-library/react";
import { StatusIcon, type StatusKind } from "./StatusIcon";

const kinds: StatusKind[] = ["ok", "err", "run", "warn", "q", "skip", "open", "closed", "pr", "draft"];

it.each(kinds)("renders %s with an accessible label", (k) => {
  render(<StatusIcon s={k} />);
  expect(screen.getByRole("img", { name: k })).toHaveAttribute("data-status", k);
});

it("accepts a custom label", () => {
  render(<StatusIcon s="ok" label="Passed" />);
  expect(screen.getByRole("img", { name: "Passed" })).toBeInTheDocument();
});
