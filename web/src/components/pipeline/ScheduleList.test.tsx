import { act, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Router } from "../../router/Router";
import { mockFetch } from "../../test-utils/mockFetch";
import { ScheduleList } from "./ScheduleList";

const entry = { index: 0, cron: "0 2 * * *", timezone: "UTC", branch: "main", next_at: "2026-11-03T02:00:00Z" };

it("lists entries with the next fire time and the last Run link", async () => {
  mockFetch({ "GET /api/v1/repos/o/r/pipelines/nightly/schedules": { body: { schedules: [{ ...entry, last_run_number: 7 }] } } });
  render(<Router><ScheduleList owner="o" repo="r" stem="nightly" /></Router>);
  expect(await screen.findByText("0 2 * * *")).toBeInTheDocument();
  expect(screen.getByText(/Next: .*02:00/)).toBeInTheDocument();
  expect(screen.getByRole("link", { name: "Run #7" })).toHaveAttribute("href", "/o/r/runs/7");
});

it("Run now starts the entry and refreshes the list", async () => {
  let last = 0;
  const calls = mockFetch({
    "GET /api/v1/repos/o/r/pipelines/nightly/schedules": () => ({ body: { schedules: [{ ...entry, last_run_number: last || undefined }] } }),
    "POST /api/v1/repos/o/r/pipelines/nightly/schedules/0/run": () => { last = 9; return { status: 201, body: { number: 9 } }; },
  });
  render(<Router><ScheduleList owner="o" repo="r" stem="nightly" /></Router>);
  await userEvent.click(await screen.findByRole("button", { name: "Run schedule #1 now" }));
  expect(await screen.findByRole("link", { name: "Run #9" })).toBeInTheDocument();
  expect(calls.some((c) => c.key === "POST /api/v1/repos/o/r/pipelines/nightly/schedules/0/run")).toBe(true);
});

it("renders nothing without registered entries", async () => {
  mockFetch({ "GET /api/v1/repos/o/r/pipelines/p/schedules": { body: { schedules: [] } } });
  const { container } = render(<Router><ScheduleList owner="o" repo="r" stem="p" /></Router>);
  await act(async () => { await new Promise((r) => setTimeout(r, 20)); });
  expect(container).toBeEmptyDOMElement();
});
