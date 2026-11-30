import { fireEvent, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { LogView } from "./LogView";
import type { LogEntry, StepInfo } from "../lib/logRows";

const mk = (n: number, step: number, text: string, stream: LogEntry["stream"] = "stdout"): LogEntry => ({ n, step, ts: "", stream, text });
const steps: StepInfo[] = [
  { idx: 0, name: "build", status: "completed", conclusion: "success" },
  { idx: 1, name: "test", status: "completed", conclusion: "failure" },
];
const lines = [mk(1, -1, "pulling"), mk(2, 0, "compiling"), mk(3, 1, "FAIL", "stderr"), mk(4, 1, "\x1b[31mred\x1b[0m")];

beforeEach(() => { window.history.replaceState(null, "", "/"); });

it("collapses successful Steps when complete and expands failed ones", () => {
  render(<LogView lines={lines} steps={steps} complete />);
  expect(screen.queryByText("compiling")).toBeNull();
  expect(screen.getByText("FAIL").closest(".tx")).toHaveClass("e");
  expect(screen.getByText("red")).toHaveStyle({ color: "#cd3131" });
});

it("expands everything while the Job is running and shows the tail marker", () => {
  render(<LogView lines={lines} steps={steps} complete={false} streaming />);
  expect(screen.getByText("compiling")).toBeInTheDocument();
  expect(screen.getByText(/streaming/)).toBeInTheDocument();
});

it("toggles a Step section", () => {
  render(<LogView lines={lines} steps={steps} complete />);
  fireEvent.click(screen.getByRole("button", { name: /build/ }));
  expect(screen.getByText("compiling")).toBeInTheDocument();
});

it("searches and reports matches", () => {
  render(<LogView lines={lines} steps={steps} complete={false} />);
  const box = screen.getByLabelText("Search log");
  fireEvent.change(box, { target: { value: "fail" } });
  expect(screen.getByText("1 of 1")).toBeInTheDocument();
  fireEvent.change(box, { target: { value: "zzz" } });
  expect(screen.getByText("no matches")).toBeInTheDocument();
});

it("selects lines, shift-click extends the range and updates the hash", () => {
  render(<LogView lines={lines} steps={steps} complete={false} />);
  fireEvent.click(screen.getByRole("button", { name: "Line 2" }));
  expect(window.location.hash).toBe("#L2");
  fireEvent.click(screen.getByRole("button", { name: "Line 4" }), { shiftKey: true });
  expect(window.location.hash).toBe("#L2-L4");
  expect(document.getElementById("L3")).toHaveClass("sel");
});

it("opens a collapsed Step for a deep link", () => {
  window.history.replaceState(null, "", "/#L2");
  render(<LogView lines={lines} steps={steps} complete />);
  expect(screen.getByText("compiling")).toBeInTheDocument();
});

it("virtualises: only a window of a huge log is in the DOM", () => {
  const big = Array.from({ length: 100_000 }, (_, i) => mk(i + 1, 0, `line ${i + 1}`));
  render(<LogView lines={big} steps={[{ idx: 0, name: "s", status: "completed", conclusion: "failure" }]} complete={false} />);
  expect(document.querySelectorAll(".ln").length).toBeLessThan(200);
});

it("follow toggles with f and shows Jump to latest when paused", () => {
  render(<LogView lines={lines} steps={steps} complete={false} streaming />);
  const btn = screen.getByRole("button", { name: /Follow/ });
  expect(btn).toHaveAttribute("aria-pressed", "true");
  fireEvent.keyDown(window, { key: "f" });
  expect(btn).toHaveAttribute("aria-pressed", "false");
  fireEvent.click(screen.getByRole("button", { name: "Jump to latest" }));
  expect(btn).toHaveAttribute("aria-pressed", "true");
});

it("shows truncated and expired notices", () => {
  render(<LogView lines={[]} steps={[]} complete truncated expired />);
  expect(screen.getByText(/truncated/)).toBeInTheDocument();
  expect(screen.getByText(/Logs expired/)).toBeInTheDocument();
});

describe("failure ranges (M15)", () => {
  const mk = (n: number): LogEntry => ({ n, step: 0, ts: "2026-01-01T00:00:00Z", stream: "stdout", text: `line ${n}` });
  const lines = Array.from({ length: 30 }, (_, i) => mk(i + 1));
  const steps = [{ idx: 0, name: "test", status: "completed", conclusion: "failure" }];
  it("n and p walk the finding ranges, wrap, and show the position", async () => {
    window.history.replaceState(null, "", "/");
    render(<LogView lines={lines} steps={steps} complete failureRanges={[[3, 4], [10, 12], [20, 20]]} />);
    expect(screen.getByLabelText("Failure position")).toHaveTextContent("3 failures");
    await userEvent.keyboard("n");
    expect(screen.getByLabelText("Failure position")).toHaveTextContent("1 / 3");
    expect(window.location.hash).toBe("#L3-L4");
    await userEvent.keyboard("n");
    expect(window.location.hash).toBe("#L10-L12");
    await userEvent.keyboard("nn");
    expect(screen.getByLabelText("Failure position")).toHaveTextContent("1 / 3");
    await userEvent.keyboard("p");
    expect(screen.getByLabelText("Failure position")).toHaveTextContent("3 / 3");
    expect(window.location.hash).toBe("#L20");
  });
  it("marks failure lines with a gutter marker", () => {
    window.history.replaceState(null, "", "/");
    const { container } = render(<LogView lines={lines} steps={steps} complete failureRanges={[[3, 4]]} />);
    expect(container.querySelector("#L3")).toHaveAttribute("data-failure", "true");
    expect(container.querySelector("#L5")).not.toHaveAttribute("data-failure");
  });
});
