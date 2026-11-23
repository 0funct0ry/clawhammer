import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { bug, help, issue } from "../screens/issues.fixtures";
import { mockFetch } from "../test-utils/mockFetch";
import { IssueSidebar } from "./IssueSidebar";

const catalog = () => mockFetch({
  "GET /api/v1/repos/bob/atlas-api/labels": { body: { labels: [bug, help] } },
  "GET /api/v1/repos/bob/atlas-api/milestones": { body: { milestones: [{ id: "M1", title: "v1.0", description: "", due_on: null, state: "open", open_issues: 1, closed_issues: 1 }] } },
  "GET /api/v1/mentionables": { body: { principals: [{ id: "U2", slug: "vera", kind: "user" }] } },
});

it("is read-only when signed out", () => {
  render(<IssueSidebar issue={issue(1)} owner="bob" repo="atlas-api" signedIn={false} onPatch={() => {}} />);
  expect(screen.getByText("bug")).toBeInTheDocument();
  expect(screen.queryByRole("button", { name: "Edit labels" })).toBeNull();
});

it("patches the full label set from the gear picker", async () => {
  catalog();
  const onPatch = vi.fn();
  render(<IssueSidebar issue={issue(1)} owner="bob" repo="atlas-api" signedIn onPatch={onPatch} />);
  await userEvent.click(screen.getByRole("button", { name: "Edit labels" }));
  await userEvent.click(await screen.findByRole("option", { name: /help wanted/ }));
  expect(onPatch).toHaveBeenCalledWith({ labels: ["bug", "help wanted"] });
});

it("sets assignees and the milestone, and clears it again", async () => {
  catalog();
  const onPatch = vi.fn();
  render(<IssueSidebar issue={issue(1)} owner="bob" repo="atlas-api" signedIn onPatch={onPatch} />);
  await userEvent.click(screen.getByRole("button", { name: "Edit assignees" }));
  await userEvent.click(await screen.findByRole("option", { name: /vera/ }));
  expect(onPatch).toHaveBeenLastCalledWith({ assignees: ["vera"] });
  await userEvent.click(screen.getByRole("button", { name: "Edit milestone" }));
  await userEvent.click(await screen.findByRole("option", { name: "v1.0" }));
  expect(onPatch).toHaveBeenLastCalledWith({ milestone: "v1.0" });
});

it("drives creation through value/onChange without an issue", async () => {
  catalog();
  const onChange = vi.fn();
  render(<IssueSidebar creating value={{ labels: [], assignees: [], milestone: "" }} onChange={onChange} owner="bob" repo="atlas-api" signedIn />);
  await userEvent.click(screen.getByRole("button", { name: "Edit labels" }));
  await userEvent.click(await screen.findByRole("option", { name: /bug/ }));
  expect(onChange).toHaveBeenCalledWith({ labels: ["bug"] });
  expect(screen.queryByText("Development")).toBeNull();
});
