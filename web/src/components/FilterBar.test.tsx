import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { FilterBar } from "./FilterBar";
import { bug } from "../screens/issues.fixtures";

const ms = [{ id: "M1", title: "v1.0", description: "", due_on: null, state: "open" as const, open_issues: 1, closed_issues: 0 }];
const props = { labels: [bug], milestones: ms, people: [{ id: "U1", slug: "bob", kind: "user" }], total: 2, selected: 0, onSelectAll: () => {} };

it("rewrites the query from each dropdown", async () => {
  const onQuery = vi.fn();
  render(<FilterBar kind="issues" q="is:open" onQuery={onQuery} {...props} />);
  await userEvent.click(screen.getByRole("button", { name: "Filter by milestone" }));
  await userEvent.click(screen.getByRole("menuitemcheckbox", { name: "v1.0" }));
  expect(onQuery).toHaveBeenLastCalledWith("is:open milestone:v1.0");
  await userEvent.click(screen.getByRole("button", { name: "Filter by assignee" }));
  await userEvent.click(screen.getByRole("menuitemcheckbox", { name: "Me" }));
  expect(onQuery).toHaveBeenLastCalledWith("is:open assignee:@me");
  await userEvent.click(screen.getByRole("button", { name: "Sort" }));
  await userEvent.click(screen.getByRole("menuitemcheckbox", { name: "Oldest" }));
  expect(onQuery).toHaveBeenLastCalledWith("is:open sort:created-asc");
});

it("offers Reviewer instead of Assignee on Pull Requests and swaps in the bulk bar when rows are selected", () => {
  const { rerender } = render(<FilterBar kind="pulls" q="is:open" onQuery={() => {}} {...props} />);
  expect(screen.getByRole("button", { name: "Filter by reviewer" })).toBeInTheDocument();
  expect(screen.queryByRole("button", { name: "Filter by assignee" })).toBeNull();
  rerender(<FilterBar kind="pulls" q="is:open" onQuery={() => {}} {...props} selected={1} bulk={<span>bulk bar</span>} />);
  expect(screen.getByText("bulk bar")).toBeInTheDocument();
  expect(screen.queryByRole("button", { name: "Sort" })).toBeNull();
});
