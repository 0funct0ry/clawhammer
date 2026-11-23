import { render, screen } from "@testing-library/react";
import { Avatar } from "./Avatar";

it("shows user initials and agent squares", () => {
  render(<><Avatar who="daniel" name="Daniel Brooks" /><Avatar who="scout" sm agent /></>);
  expect(screen.getByTitle("Daniel Brooks")).toHaveTextContent("DB");
  expect(screen.getByTitle("scout")).toHaveClass("av", "sm", "agent");
  expect(screen.getByTitle("scout")).toHaveTextContent("SC");
});

it("uses the given display name and a handle-derived colour for real accounts", () => {
  render(<Avatar who="bob" name="Bob Stone" />);
  expect(screen.getByTitle("Bob Stone")).toHaveTextContent("BS");
  expect(screen.getByTitle("Bob Stone")).not.toHaveClass("agent");
});
