import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { PullFileTree } from "./PullFileTree";

const files = [{ path: "a/b.go", status: "M" as const, added: 2, deleted: 1 }, { path: "c.go", status: "A" as const, added: 5, deleted: 0 }];

it("lists files with counts and scrolls to the clicked one", async () => {
  const target = document.createElement("div");
  target.id = "file-c.go";
  target.scrollIntoView = vi.fn();
  document.body.appendChild(target);
  render(<PullFileTree files={files} viewed={{ "a/b.go": true }} />);
  expect(screen.getByText("a/b.go")).toBeInTheDocument();
  expect(screen.getByText("+5 −0")).toBeInTheDocument();
  expect(screen.getByText("✓")).toBeInTheDocument();
  await userEvent.click(screen.getByText("c.go"));
  expect(target.scrollIntoView).toHaveBeenCalled();
  target.remove();
});

it("shows an empty state", () => {
  render(<PullFileTree files={[]} />);
  expect(screen.getByText("No files.")).toBeInTheDocument();
});
