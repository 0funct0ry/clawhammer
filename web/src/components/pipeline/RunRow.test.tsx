import { render, screen } from "@testing-library/react";
import { Router } from "../../router/Router";
import { RunRow } from "./RunRow";

const run = { id: "R", number: 318, pipeline: "ci", pipeline_name: "CI", title: "Fix flaky test", trigger: "push", ref: "refs/heads/main", sha: "abc", status: "completed", conclusion: "failure",
  approval: "none", created_at: "2026-01-01T00:00:00Z", started_at: "2026-01-01T00:00:00Z", completed_at: "2026-01-01T00:02:05Z" };

it("links to the Run and shows title, pipeline, trigger, ref and duration", () => {
  render(<Router><RunRow run={run} owner="o" repo="r" /></Router>);
  const a = screen.getByRole("link");
  expect(a).toHaveAttribute("href", "/o/r/runs/318");
  expect(a).toHaveAttribute("data-row");
  expect(a.textContent).toContain("Fix flaky test");
  expect(a.textContent).toContain("CI #318");
  expect(screen.getByText("push")).toBeInTheDocument();
  expect(screen.getByText("main")).toBeInTheDocument();
  expect(screen.getByText("2m 5s")).toBeInTheDocument();
  expect(screen.getByRole("img", { name: "failure" })).toBeInTheDocument();
});

it("prefixes the Repository in cross-Repository lists and shows why a Run waits", () => {
  render(<Router><RunRow run={{ ...run, status: "queued", conclusion: "", approval: "required", ref: "refs/pull/7/head" }} owner="o" repo="r" showRepo /></Router>);
  expect(screen.getByRole("link").textContent).toContain("o/r · CI #318 · waiting for approval");
  expect(screen.getByText("#7")).toBeInTheDocument();
});
