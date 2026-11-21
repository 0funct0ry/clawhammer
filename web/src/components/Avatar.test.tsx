import { render, screen } from "@testing-library/react";
import { Avatar } from "./Avatar";

it("shows user initials and agent squares", () => {
  render(<><Avatar who="daniel" /><Avatar who="scout" sm /></>);
  expect(screen.getByTitle("Daniel Brooks")).toHaveTextContent("DB");
  expect(screen.getByTitle("scout")).toHaveClass("av", "sm", "agent");
  expect(screen.getByTitle("scout")).toHaveTextContent("SC");
});
