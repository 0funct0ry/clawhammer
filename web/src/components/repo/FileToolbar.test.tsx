import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Router } from "../../router/Router";
import { FileToolbar } from "./FileToolbar";

const props = { base: "/a/b", repo: "b", refName: "main", sha: "c".repeat(40), path: "src/x y.go", raw: "/a/b/raw/main/src/x%20y.go" };

it("links Raw, Permalink (at the commit) and History, and offers Download in code mode only", () => {
  const { rerender } = render(<Router><FileToolbar {...props} mode="code" /></Router>);
  expect(screen.getByRole("link", { name: "Raw" })).toHaveAttribute("href", props.raw);
  expect(screen.getByRole("link", { name: "Permalink" })).toHaveAttribute("href", `/a/b/blob/${props.sha}/src/x%20y.go`);
  expect(screen.getByRole("link", { name: "History" })).toHaveAttribute("href", "/a/b/commits/main?path=src%2Fx%20y.go");
  expect(screen.getByRole("link", { name: "Download" })).toBeInTheDocument();
  rerender(<Router><FileToolbar {...props} mode="blame" /></Router>);
  expect(screen.queryByRole("link", { name: "Download" })).toBeNull();
});

it("switches to Blame and copies the path", async () => {
  const write = vi.fn().mockResolvedValue(undefined);
  Object.defineProperty(navigator, "clipboard", { value: { writeText: write }, configurable: true });
  render(<Router><FileToolbar {...props} mode="code" /></Router>);
  await userEvent.click(screen.getByRole("button", { name: "Copy path" }));
  expect(write).toHaveBeenCalledWith("src/x y.go");
  await userEvent.click(screen.getByRole("radio", { name: "Blame" }));
  expect(window.location.pathname).toBe("/a/b/blame/main/src/x%20y.go");
});
