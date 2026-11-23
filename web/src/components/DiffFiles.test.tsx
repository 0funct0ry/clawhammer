import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { vi } from "vitest";
import type { FileDoc } from "../lib/browse";
import { DiffFiles } from "./DiffFiles";

const h = { old_start: 1, old_lines: 1, new_start: 1, new_lines: 1, lines: [{ kind: "+" as const, new: 1, text: "x" }] };
const files: FileDoc[] = [{ path: "a.go", status: "M", added: 1, deleted: 0, hunks: [h] }, { path: "b.go", status: "M", added: 5, deleted: 2, lazy: true }];

it("summarises, toggles layout and whitespace, and lazily loads a withheld file", async () => {
  const loadFile = vi.fn(async () => ({ ...files[1], hunks: [h], lazy: false }));
  const onIgnoreWs = vi.fn();
  const { container } = render(<DiffFiles files={files} ignoreWs={false} onIgnoreWs={onIgnoreWs} loadFile={loadFile} />);
  expect(screen.getByText("2 changed files")).toBeInTheDocument();
  fireEvent.click(screen.getByText("Split"));
  expect(container.querySelector(".diff.split")).toBeTruthy();
  fireEvent.click(screen.getByText("Hide whitespace"));
  expect(onIgnoreWs).toHaveBeenCalledWith(true);
  fireEvent.click(screen.getByText("Load diff"));
  await waitFor(() => expect(loadFile).toHaveBeenCalledWith("b.go"));
  await waitFor(() => expect(screen.queryByText("Load diff")).toBeNull());
});

it("says so when nothing changed", () => {
  render(<DiffFiles files={[]} ignoreWs={false} onIgnoreWs={() => {}} loadFile={async () => undefined} />);
  expect(screen.getByText("No changes.")).toBeInTheDocument();
});

it("counts viewed files, controlled by the parent", () => {
  const onViewedChange = vi.fn();
  render(<DiffFiles files={files} ignoreWs={false} onIgnoreWs={() => {}} loadFile={async () => undefined} viewedPaths={["a.go"]} onViewedChange={onViewedChange} />);
  expect(screen.getByText("1 / 2 viewed")).toBeInTheDocument();
  fireEvent.click(screen.getAllByLabelText(/Viewed/)[0]);
  expect(onViewedChange).toHaveBeenCalledWith("a.go", false);
});
