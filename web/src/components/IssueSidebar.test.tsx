import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { bug, help, issue } from "../screens/issues.fixtures";
import { mockFetch } from "../test-utils/mockFetch";
import { IssueSidebar } from "./IssueSidebar";

it("is read-only when signed out", () => {
  render(<IssueSidebar issue={issue(1)} owner="bob" repo="atlas-api" signedIn={false} onPatch={() => {}} />);
  expect(screen.getByText("bug")).toBeInTheDocument();
  expect(screen.queryByRole("button", { name: "Edit labels" })).toBeNull();
});

it("patches the full label set when one is toggled", async () => {
  mockFetch({
    "GET /api/v1/repos/bob/atlas-api/labels": { body: { labels: [bug, help] } },
    "GET /api/v1/repos/bob/atlas-api/milestones": { body: { milestones: [] } },
    "GET /api/v1/mentionables": { body: { principals: [] } },
  });
  const onPatch = vi.fn();
  render(<IssueSidebar issue={issue(1)} owner="bob" repo="atlas-api" signedIn onPatch={onPatch} />);
  await userEvent.click(screen.getByRole("button", { name: "Edit labels" }));
  await userEvent.click(await screen.findByRole("menuitem", { name: /help wanted/ }));
  expect(onPatch).toHaveBeenCalledWith({ labels: ["bug", "help wanted"] });
});
