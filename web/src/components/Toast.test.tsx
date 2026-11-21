import { act, render, screen } from "@testing-library/react";
import { Toast } from "./Toast";
import { toast } from "./toastBus";

it("shows and expires a toast", () => {
  vi.useFakeTimers();
  render(<Toast ttl={100} />);
  act(() => toast("Saved"));
  expect(screen.getByRole("status")).toHaveTextContent("Saved");
  expect(screen.getByRole("status")).toHaveClass("on");
  act(() => { vi.advanceTimersByTime(200); });
  expect(screen.getByRole("status")).not.toHaveClass("on");
  vi.useRealTimers();
});
