import { fireEvent, render, screen } from "@testing-library/react";
import { ToastItem } from "./ToastItem";

it("shows the title and the muted description", () => {
  render(<ToastItem text="Event created" kind="success" description="Sunday, December 3 at 9:00 AM" onClose={() => {}} />);
  expect(screen.getByText("Event created")).toBeInTheDocument();
  expect(screen.getByText("Sunday, December 3 at 9:00 AM")).toBeInTheDocument();
});

it("runs the action and then closes", () => {
  const onClick = vi.fn();
  const onClose = vi.fn();
  render(<ToastItem text="Event created" kind="info" action={{ label: "Undo", onClick }} onClose={onClose} />);
  fireEvent.click(screen.getByRole("button", { name: "Undo" }));
  expect(onClick).toHaveBeenCalled();
  expect(onClose).toHaveBeenCalled();
});

it("announces errors as alerts and has a close button", () => {
  const onClose = vi.fn();
  render(<ToastItem text="Failed" kind="error" onClose={onClose} />);
  expect(screen.getByRole("alert")).toHaveTextContent("Failed");
  expect(screen.queryByRole("button", { name: "Undo" })).toBeNull();
  fireEvent.click(screen.getByRole("button", { name: "Dismiss notification" }));
  expect(onClose).toHaveBeenCalled();
});
