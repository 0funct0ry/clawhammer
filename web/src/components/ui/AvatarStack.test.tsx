import { render, screen } from "@testing-library/react";
import { AvatarStack } from "./AvatarStack";

it("caps at max and shows overflow", () => {
  const people = ["a", "b", "c", "d", "e", "f"].map((name) => ({ name }));
  render(<AvatarStack people={people} max={3} />);
  expect(screen.getAllByRole("img")).toHaveLength(3);
  expect(screen.getByText("+3")).toBeInTheDocument();
});
