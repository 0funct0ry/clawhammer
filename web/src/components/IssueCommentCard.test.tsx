import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { IssueCommentCard } from "./IssueCommentCard";

const base = { author: "bob", createdAt: "2026-01-01T00:00:00Z", bodyHtml: "<p>hello</p>", body: "hello", reactions: [], signedIn: true, owner: "bob", repo: "atlas-api", onReact: () => {} };

it("renders the body and offers no editing to other people", async () => {
  render(<IssueCommentCard {...base} canEdit={false} onSave={async () => {}} />);
  expect(screen.getByText("hello")).toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: "More actions" }));
  expect(screen.queryByRole("menuitem", { name: "Edit" })).toBeNull();
});

it("shows the role badge and the quote and reference actions", async () => {
  const onQuote = vi.fn();
  const onReference = vi.fn();
  render(<IssueCommentCard {...base} role="Author" anchor="c1" canEdit={false} onSave={async () => {}} onQuote={onQuote} onReference={onReference} />);
  expect(screen.getByText("Author")).toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: "More actions" }));
  await userEvent.click(screen.getByRole("menuitem", { name: "Quote reply" }));
  expect(onQuote).toHaveBeenCalledWith("hello");
  await userEvent.click(screen.getByRole("button", { name: "More actions" }));
  await userEvent.click(screen.getByRole("menuitem", { name: "Reference in new issue" }));
  expect(onReference).toHaveBeenCalled();
});

it("edits and saves the body, and can delete", async () => {
  const onSave = vi.fn(async () => {});
  const onDelete = vi.fn();
  render(<IssueCommentCard {...base} canEdit onSave={onSave} onDelete={onDelete} />);
  await userEvent.click(screen.getByRole("button", { name: "More actions" }));
  await userEvent.click(screen.getByRole("menuitem", { name: "Delete" }));
  expect(onDelete).toHaveBeenCalled();
  await userEvent.click(screen.getByRole("button", { name: "More actions" }));
  await userEvent.click(screen.getByRole("menuitem", { name: "Edit" }));
  const ta = screen.getByLabelText("Edit comment");
  await userEvent.clear(ta);
  await userEvent.type(ta, "changed");
  await userEvent.click(screen.getByRole("button", { name: "Save" }));
  expect(onSave).toHaveBeenCalledWith("changed");
});
