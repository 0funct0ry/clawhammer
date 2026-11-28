import { render, screen } from "@testing-library/react";
import { Notifications } from "./Notifications";

it("shows the inbox heading and an empty state", () => {
  render(<Notifications />);
  expect(screen.getByRole("heading", { name: "Notifications" })).toBeInTheDocument();
  expect(screen.getByText("You're all caught up")).toBeInTheDocument();
});
