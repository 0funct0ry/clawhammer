import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { vi } from "vitest";
import type { RunnerJson } from "../lib/runners";
import { RemoveRunnerDialog } from "./RemoveRunnerDialog";

const r = { id: "1", name: "box" } as RunnerJson;

it("stays closed without a Runner and confirms with it", async () => {
  const ok = vi.fn();
  const { rerender } = render(<RemoveRunnerDialog runner={null} onClose={() => {}} onConfirm={ok} />);
  expect(screen.queryByRole("dialog")).toBeNull();
  rerender(<RemoveRunnerDialog runner={r} onClose={() => {}} onConfirm={ok} />);
  await userEvent.click(screen.getByRole("button", { name: "Remove Runner" }));
  expect(ok).toHaveBeenCalledWith(r);
});
