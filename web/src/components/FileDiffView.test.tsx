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

describe("review hooks", () => {
  const thread = { root: { id: "T1", review_id: "V", author: { id: "U", slug: "mira", kind: "user" }, path: "a.go", side: "right" as const, line: 2, commit_sha: "x", body: "hm", outdated: false, resolved: false, applied: false, pending: false, created_at: "", edited_at: null }, replies: [] };

  it("turns line numbers into comment buttons and reports shift", () => {
    const onLineClick = vi.fn();
    render(<FileDiffView file={file} onLineClick={onLineClick} />);
    const [del, add] = screen.getAllByLabelText("Comment on line 2"); // the removed line (left), then the added line (right)
    fireEvent.click(add, { shiftKey: true });
    expect(onLineClick).toHaveBeenCalledWith(2, "right", true);
    fireEvent.click(del);
    expect(onLineClick).toHaveBeenCalledWith(2, "left", false);
  });

  it("renders threads and the composer under their line, and owners in the header", () => {
    render(<FileDiffView file={file} owners={["mira", "org/be"]} threads={[thread]} renderThread={(t, orig) => <div>thread {t.root.id} {orig.join("|")}</div>}
      composer={{ side: "left", line: 2 }} renderComposer={(a, sel) => <div>composer {a.side}:{a.line} {sel.join("|")}</div>} />);
    expect(screen.getByText("thread T1 new")).toBeInTheDocument();
    expect(screen.getByText("composer left:2 old")).toBeInTheDocument();
    expect(screen.getByText("owner: @mira, @org/be")).toBeInTheDocument();
  });

  it("anchors threads in split layout too", () => {
    render(<FileDiffView file={file} split threads={[thread]} renderThread={(t) => <div>thread {t.root.id}</div>} />);
    expect(screen.getByText("thread T1")).toBeInTheDocument();
  });
});

it("keeps line numbers and the +/− marker out of the code cell", () => {
  const f = { path: "main.go", status: "A" as const, added: 1, deleted: 0, binary: false, hunks: [{ old_start: 0, old_lines: 0, new_start: 43, new_lines: 1, lines: [{ kind: "+" as const, new: 43, text: "package main" }] }] };
  const { container } = render(<FileDiffView file={f} />);
  const cells = [...container.querySelectorAll("tr[data-kind='+'] td")].map((td) => td.textContent);
  expect(cells).toEqual(["", "43", "+", "package main"]);
  expect(container.textContent).not.toContain("43package");
});

it("collapses the body from the header button and offers Copy path in the menu", async () => {
  const { default: userEvent } = await import("@testing-library/user-event");
  const { container } = render(<FileDiffView file={file} />);
  expect(container.querySelector("tr.a")).not.toBeNull();
  await userEvent.click(screen.getByRole("button", { name: "Collapse a.go" }));
  expect(container.querySelector("tr.a")).toBeNull();
  expect(screen.getByRole("button", { name: "Expand a.go" })).toHaveAttribute("aria-expanded", "false");
  await userEvent.click(screen.getByRole("button", { name: "Actions for a.go" }));
  expect(screen.getByRole("menuitem", { name: /Copy path/ })).toBeInTheDocument();
});
