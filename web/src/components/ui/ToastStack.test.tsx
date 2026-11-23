import { act, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { toast } from "../toastBus";
import { ToastStack } from "./ToastStack";

it("shows a toast and dismisses it", async () => {
  render(<ToastStack />);
  act(() => toast("Saved", "success", { description: "all good" }));
  expect(screen.getByRole("status")).toHaveTextContent("Saved");
  expect(screen.getByText("all good")).toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: "Dismiss" }));
  expect(screen.queryByText("Saved")).toBeNull();
});
it("errors are alerts; the action runs and closes", async () => {
  const undo = vi.fn();
  render(<ToastStack />);
  act(() => toast("Failed", "error", { action: { label: "Retry", onClick: undo } }));
  expect(screen.getByRole("alert")).toHaveTextContent("Failed");
  await userEvent.click(screen.getByRole("button", { name: "Retry" }));
  expect(undo).toHaveBeenCalled();
  expect(screen.queryByText("Failed")).toBeNull();
});
it("keeps at most four", () => {
  render(<ToastStack />);
  act(() => { for (let i = 0; i < 6; i++) toast(`t${i}`); });
  expect(screen.getAllByRole("status")).toHaveLength(4);
});
it("auto-dismisses after ttl", () => {
  vi.useFakeTimers();
  render(<ToastStack ttl={1000} />);
  act(() => toast("bye"));
  act(() => { vi.advanceTimersByTime(1100); });
  expect(screen.queryByText("bye")).toBeNull();
  vi.useRealTimers();
});
