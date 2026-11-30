import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import type { RunnerJson } from "../lib/runners";
import { RunnersPanel } from "./RunnersPanel";

const mk = (over: Partial<RunnerJson>): RunnerJson => ({ id: "1", name: "box", kind: "standalone", scope: "repo", executor: "docker", labels: ["linux", "gpu"], version: "1.2", os: "linux", arch: "amd64", max_concurrency: 2, allow_shell: false,
  status: "online", disabled: false, current_jobs: [], registered_at: "2026-01-01T00:00:00Z", last_seen_at: new Date().toISOString(), ...over });

it("lists Runners with status, scope, labels and current Jobs; inherited ones are read-only", async () => {
  mockFetch({ "GET /api/v1/repos/o/r/runners": { body: { registration_tokens: [], runners: [
    mk({ current_jobs: [{ job_id: "J9", run_number: 4, repo: "o/r" }] }),
    mk({ id: "2", name: "shared", scope: "owner", inherited: true, status: "offline", labels: ["arm64"] }),
    mk({ id: "3", name: "embedded", kind: "embedded", scope: "site", status: "unavailable", status_detail: "No container runtime reachable at /var/run/docker.sock", inherited: true }),
  ] } } });
  render(<Router><RunnersPanel base="/repos/o/r" /></Router>);
  expect(await screen.findByText("box")).toBeInTheDocument();
  expect(screen.getAllByText("gpu").length).toBeGreaterThan(0);
  expect(screen.getByRole("link", { name: "o/r #4" })).toHaveAttribute("href", "/o/r/runs/4/jobs/J9");
  expect(screen.getAllByText("available to this Repository")).toHaveLength(2);
  expect(screen.getByText(/No container runtime reachable/)).toBeInTheDocument();
  expect(screen.getByRole("button", { name: "Actions for box" })).toBeInTheDocument();
  expect(screen.queryByRole("button", { name: "Actions for shared" })).toBeNull();
});

it("disables a Runner and removes one after confirmation", async () => {
  let runners = [mk({})];
  const calls = mockFetch({
    "GET /api/v1/user/runners": () => ({ body: { runners, registration_tokens: [] } }),
    "PATCH /api/v1/runners/1": { status: 204 },
    "DELETE /api/v1/runners/1": () => { runners = []; return { status: 204 }; },
  });
  render(<Router><RunnersPanel base="/user" /></Router>);
  await userEvent.click(await screen.findByRole("button", { name: "Actions for box" }));
  await userEvent.click(screen.getByRole("menuitem", { name: "Disable" }));
  expect(JSON.parse(String(calls.find((c) => c.key === "PATCH /api/v1/runners/1")!.init!.body))).toEqual({ disabled: true });
  await userEvent.click(screen.getByRole("button", { name: "Actions for box" }));
  await userEvent.click(screen.getByRole("menuitem", { name: "Remove…" }));
  await userEvent.click(within(screen.getByRole("dialog")).getByRole("button", { name: "Remove Runner" }));
  expect(await screen.findByText("No Runners yet")).toBeInTheDocument();
});

it("the embedded Runner can be disabled but not removed", async () => {
  mockFetch({ "GET /api/v1/runners": { body: { registration_tokens: [], runners: [mk({ kind: "embedded", name: "embedded", scope: "site" })] } } });
  render(<Router><RunnersPanel base="" /></Router>);
  await userEvent.click(await screen.findByRole("button", { name: "Actions for embedded" }));
  expect(screen.getByRole("menuitem", { name: "Disable" })).toBeInTheDocument();
  expect(screen.queryByRole("menuitem", { name: "Remove…" })).toBeNull();
});

it("shows the empty state, the token table and a refusal", async () => {
  mockFetch({ "GET /api/v1/orgs/acme/runners": { body: { runners: [], registration_tokens: [{ id: "t", scope: "owner", status: "active", created_at: "2026-01-01T00:00:00Z", expires_at: "2026-01-02T00:00:00Z" }] } },
    "GET /api/v1/orgs/nope/runners": { status: 403, body: { detail: "you cannot manage Runners here" } } });
  const a = render(<Router><RunnersPanel base="/orgs/acme" /></Router>);
  expect(await screen.findByText("No Runners yet")).toBeInTheDocument();
  expect(screen.getByRole("table", { name: "Registration tokens" })).toBeInTheDocument();
  a.unmount();
  render(<Router><RunnersPanel base="/orgs/nope" /></Router>);
  expect(await screen.findByRole("alert")).toHaveTextContent("you cannot manage Runners here");
});
