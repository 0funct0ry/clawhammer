import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { mockFetch } from "../test-utils/mockFetch";
import { MilestoneDialog } from "./MilestoneDialog";

it("requires a title and creates with a due date and description", async () => {
  const onSaved = vi.fn();
  const calls = mockFetch({ "POST /api/v1/repos/bob/atlas-api/milestones": { status: 201, body: {} }, "POST /api/v1/markdown": { body: { html: "" } } });
  render(<MilestoneDialog open owner="bob" repo="atlas-api" onClose={() => {}} onSaved={onSaved} />);
  await userEvent.click(screen.getByRole("button", { name: "Create Milestone" }));
  expect(await screen.findByText("A title is required.")).toBeInTheDocument();
  await userEvent.type(screen.getByLabelText("Title"), "v1.0");
  await userEvent.type(screen.getByLabelText("Due date"), "2026-12-01");
  await userEvent.type(screen.getByLabelText("Milestone description"), "Ship it");
  await userEvent.click(screen.getByRole("button", { name: "Create Milestone" }));
  const post = calls.find((c) => c.key.startsWith("POST /api/v1/repos"));
  expect(JSON.parse(String(post?.init?.body))).toEqual({ title: "v1.0", description: "Ship it", due_on: "2026-12-01T00:00:00Z" });
  expect(onSaved).toHaveBeenCalled();
});

it("edits an existing Milestone by title", async () => {
  const calls = mockFetch({ "PATCH /api/v1/repos/bob/atlas-api/milestones/v1.0": { body: {} } });
  const m = { id: "M1", title: "v1.0", description: "d", due_on: null, state: "open" as const, open_issues: 0, closed_issues: 0 };
  render(<MilestoneDialog open owner="bob" repo="atlas-api" milestone={m} onClose={() => {}} onSaved={() => {}} />);
  await userEvent.click(screen.getByRole("button", { name: "Save changes" }));
  expect(calls[0].key).toBe("PATCH /api/v1/repos/bob/atlas-api/milestones/v1.0");
});
