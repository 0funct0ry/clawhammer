import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { mockFetch } from "../test-utils/mockFetch";
import { RepoFeaturesForm } from "./RepoFeaturesForm";

it("shows each feature and saves a switch at once", async () => {
  const calls = mockFetch({
    "GET /api/v1/repos/acme/atlas/features": { body: { issues: true, pulls: true, releases: true, pipelines: true } },
    "PUT /api/v1/repos/acme/atlas/features": { body: {} },
  });
  render(<RepoFeaturesForm owner="acme" repo="atlas" />);
  const sw = await screen.findByRole("switch", { name: "Issues" });
  expect(sw).toHaveAttribute("aria-checked", "true");
  await userEvent.click(sw);
  expect(JSON.parse(String(calls.find((c) => c.key.startsWith("PUT"))!.init!.body))).toEqual({ issues: false, pulls: true, releases: true, pipelines: true });
  expect(await screen.findByRole("switch", { name: "Issues" })).toHaveAttribute("aria-checked", "false");
});

it("shows the server's refusal and leaves the switch alone", async () => {
  mockFetch({
    "GET /api/v1/repos/acme/atlas/features": { body: { issues: true, pulls: true, releases: true, pipelines: true } },
    "PUT /api/v1/repos/acme/atlas/features": { status: 403, body: { rule: "repo.admin_required", detail: "you need admin rights on this Repository" } },
  });
  render(<RepoFeaturesForm owner="acme" repo="atlas" />);
  await userEvent.click(await screen.findByRole("switch", { name: "Pull Requests" }));
  expect(await screen.findByRole("alert")).toHaveTextContent("admin rights");
  expect(screen.getByRole("switch", { name: "Pull Requests" })).toHaveAttribute("aria-checked", "true");
});
