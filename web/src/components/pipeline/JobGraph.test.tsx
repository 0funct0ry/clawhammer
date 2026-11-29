import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { JobGraph } from "./JobGraph";
import type { Graph } from "../../lib/pipelines";

const g: Graph = {
  nodes: [
    { key: "lint", name: "lint", needs: [], matrix_size: 1, steps: 2, depth: 0 },
    { key: "test", name: "test", needs: ["lint"], matrix_size: 2, steps: 1, depth: 1, image: "golang:1.23" },
    { key: "build", name: "build", needs: ["test"], matrix_size: 1, steps: 1, depth: 2, when: 'git.branch == "main"' },
  ],
  edges: [{ from: "lint", to: "test" }, { from: "test", to: "build" }],
};

it("lays Jobs out in columns by needs depth with one edge per needs entry", () => {
  const { container } = render(<JobGraph graph={g} />);
  const x = (name: RegExp) => Number(screen.getByRole("button", { name }).getAttribute("transform")!.match(/translate\(([\d.]+)/)![1]);
  expect(x(/Job lint/)).toBeLessThan(x(/Job test/));
  expect(x(/Job test/)).toBeLessThan(x(/Job build/));
  expect(container.querySelectorAll("path[data-edge]")).toHaveLength(2);
  expect(screen.getByText("×2")).toBeInTheDocument();
});

it("opens and closes the detail panel", async () => {
  render(<JobGraph graph={g} />);
  await userEvent.click(screen.getByRole("button", { name: /Job build/ }));
  expect(screen.getByRole("complementary", { name: "Job build" })).toBeInTheDocument();
  expect(screen.getByText('git.branch == "main"')).toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: "Close" }));
  expect(screen.queryByRole("complementary")).toBeNull();
});

it("styles planned states", () => {
  render(<JobGraph graph={g} plan={[
    { id: "lint", key: "lint", name: "lint", check: "ci / lint", image: "x", state: "queued", timeout: "1h", steps: 2 },
    { id: "build", key: "build", name: "build", check: "ci / build", image: "x", state: "skipped", reason: "when is false", timeout: "1h", steps: 1 },
  ]} />);
  expect(screen.getByRole("button", { name: /Job build, skipped/ })).toHaveAttribute("data-state", "skipped");
});
