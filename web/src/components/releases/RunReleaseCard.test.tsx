import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { mockFetch } from "../../test-utils/mockFetch";
import { RunReleaseCard } from "./RunReleaseCard";

const url = "/api/v1/repos/bob/atlas-api/runs/7/release";

it("shows the attach outcome and a link to the Release", async () => {
  mockFetch({ [`GET ${url}`]: { body: { run_id: "x", status: "ok", message: "", assets_attached: 2, finished_at: "", release: { tag: "v1", draft: true, html_url: "/bob/atlas-api/releases/tag/v1" } } } });
  render(<RunReleaseCard owner="bob" repo="atlas-api" n={7} done canWrite />);
  expect(await screen.findByText("2 asset(s) attached.")).toBeInTheDocument();
  expect(screen.getByRole("link", { name: "v1 (draft)" })).toBeInTheDocument();
});

it("offers Retry on failure and renders nothing while the Run is live or has no outcome", async () => {
  const calls = mockFetch({ [`GET ${url}`]: { body: { run_id: "x", status: "failed", message: "blob store down", assets_attached: 0, finished_at: "" } }, [`POST ${url}/retry`]: { status: 202 } });
  const { container, rerender } = render(<RunReleaseCard owner="bob" repo="atlas-api" n={7} done canWrite />);
  await userEvent.click(await screen.findByRole("button", { name: "Retry" }));
  expect(calls.some((c) => c.key === `POST ${url}/retry`)).toBe(true);
  rerender(<RunReleaseCard owner="bob" repo="atlas-api" n={7} done={false} canWrite />);
  expect(container).toBeEmptyDOMElement();
});
