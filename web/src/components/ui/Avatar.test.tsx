import { render, screen } from "@testing-library/react";
import { Avatar } from "./Avatar";

it("shows initials for a user", () => {
  render(<Avatar name="Ada Lovelace" />);
  expect(screen.getByRole("img", { name: "Ada Lovelace" })).toHaveTextContent("AL");
});
it("agents are square with two letters", () => {
  render(<Avatar name="reviewer-bot" kind="agent" />);
  const a = screen.getByRole("img", { name: "reviewer-bot" });
  expect(a).toHaveTextContent("RE");
  expect(a).toHaveAttribute("data-kind", "agent");
});
it("supports org and sizes", () => {
  render(<Avatar name="acme" kind="org" size="lg" />);
  expect(screen.getByRole("img", { name: "acme" })).toHaveClass("size-8");
});
it("shows an uploaded image instead of initials", () => {
  render(<Avatar name="Northwind" kind="org" src="/api/v1/avatars/northwind" />);
  expect(screen.getByRole("img", { name: "Northwind" })).toHaveAttribute("src", "/api/v1/avatars/northwind");
});
