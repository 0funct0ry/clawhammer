import { render, screen } from "@testing-library/react";
import { NewMigrate } from "./NewMigrate";

it("is an honest empty state until migration exists", () => {
  render(<NewMigrate />);
  expect(screen.getByRole("heading", { name: "Migrate a Repository" })).toBeInTheDocument();
  expect(screen.getByText("Migration is not available yet")).toBeInTheDocument();
});
