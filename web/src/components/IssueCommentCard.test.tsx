import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { IssueCommentCard } from "./IssueCommentCard";

const base = { author: "bob", createdAt: "2026-01-01T00:00:00Z", bodyHtml: "<p>hello</p>", body: "hello", reactions: [], signedIn: true, owner: "bob", repo: "atlas-api", onReact: () => {} };

it("renders the body and offers no editing to other people", () => {
  render(<IssueCommentCard {...base} canEdit={false} onSave={async () => {}} />);
  expect(screen.getByText("hello")).toBeInTheDocument();
  expect(screen.queryByRole("button", { name: "Edit" })).toBeNull();
});

it("edits and saves the body, and can delete", async () => {
  const onSave = vi.fn(async () => {});
  const onDelete = vi.fn();
  render(<IssueCommentCard {...base} canEdit onSave={onSave} onDelete={onDelete} />);
  await userEvent.click(screen.getByRole("button", { name: "Delete" }));
  expect(onDelete).toHaveBeenCalled();
  await userEvent.click(screen.getByRole("button", { name: "Edit" }));
  const ta = screen.getByLabelText("Edit comment");
  await userEvent.clear(ta);
  await userEvent.type(ta, "changed");
  await userEvent.click(screen.getByRole("button", { name: "Save" }));
  expect(onSave).toHaveBeenCalledWith("changed");
});
