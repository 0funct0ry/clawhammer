import { fireEvent, render, screen } from "@testing-library/react";
import { vi } from "vitest";
import type { FileDoc } from "../lib/browse";
import { FileDiffView } from "./FileDiffView";

const file: FileDoc = { path: "a.go", status: "M", added: 1, deleted: 1, hunks: [{ old_start: 1, old_lines: 2, new_start: 1, new_lines: 2, lines: [
  { kind: " ", old: 1, new: 1, text: "keep" }, { kind: "-", old: 2, text: "old" }, { kind: "+", new: 2, text: "new" }] }] };

it("renders unified rows tinted by kind", () => {
  const { container } = render(<FileDiffView file={file} />);
  expect(container.querySelector("tr.a")).toHaveTextContent("+new");
  expect(container.querySelector("tr.d")).toHaveTextContent("-old");
});

it("lines up a replacement in split layout", () => {
  const { container } = render(<FileDiffView file={file} split />);
  expect(container.querySelector("td.d")).toHaveTextContent("old");
  expect(container.querySelector("td.a")).toHaveTextContent("new");
});

it("offers to load a withheld diff and marks binary files", () => {
  const onLoad = vi.fn();
  const { rerender } = render(<FileDiffView file={{ path: "big.txt", status: "M", added: 0, deleted: 0, lazy: true }} onLoad={onLoad} />);
  fireEvent.click(screen.getByText("Load diff"));
  expect(onLoad).toHaveBeenCalled();
  rerender(<FileDiffView file={{ path: "x.png", status: "A", added: 0, deleted: 0, binary: true }} />);
  expect(screen.getByText(/Binary file/)).toBeInTheDocument();
});

it("shows the rename source", () => {
  render(<FileDiffView file={{ ...file, status: "R", old_path: "old.go" }} />);
  expect(screen.getByText("old.go → a.go")).toBeInTheDocument();
});
