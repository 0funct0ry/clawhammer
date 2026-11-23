import { render, screen } from "@testing-library/react";
import { Badge, type BadgeVariant } from "./Badge";

const all: BadgeVariant[] = ["default", "secondary", "outline", "success", "destructive", "warning", "info", "agent", "lease"];

it.each(all)("renders %s", (v) => {
  render(<Badge variant={v}>x</Badge>);
  expect(screen.getByText("x")).toHaveAttribute("data-variant", v);
});
