import { act, fireEvent, render, screen } from "@testing-library/react";
import { Toast } from "./Toast";
import { toast } from "./toastBus";

afterEach(() => vi.useRealTimers());

it("shows a toast and removes it after the timeout", () => {
  vi.useFakeTimers();
  render(<Toast ttl={100} />);
  act(() => toast("Saved"));
  expect(screen.getByRole("status")).toHaveTextContent("Saved");
  act(() => { vi.advanceTimersByTime(150); });
  expect(screen.queryByText("Saved")).toBeNull();
});

it("stacks messages, labels the kind and lets errors stay longer", () => {
  vi.useFakeTimers();
  render(<Toast ttl={100} />);
  act(() => { toast("One"); toast("Boom", "error"); });
  expect(screen.getByText("One")).toBeInTheDocument();
  expect(screen.getByRole("alert")).toHaveTextContent("Boom");
  act(() => { vi.advanceTimersByTime(150); });
  expect(screen.queryByText("One")).toBeNull();
  expect(screen.getByText("Boom")).toBeInTheDocument();
});

it("closes a toast with its close button and keeps at most four", () => {
  render(<Toast ttl={60000} />);
  act(() => { ["a", "b", "c", "d", "e"].forEach((t) => toast(t)); });
  expect(screen.queryByText("a")).toBeNull();
  expect(screen.getAllByRole("button", { name: "Dismiss notification" })).toHaveLength(4);
  fireEvent.click(screen.getAllByRole("button", { name: "Dismiss notification" })[0]);
  expect(screen.queryByText("b")).toBeNull();
});
