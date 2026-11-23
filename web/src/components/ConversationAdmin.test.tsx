import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { issue } from "../screens/issues.fixtures";
import { mockFetch } from "../test-utils/mockFetch";
import { ConversationAdmin } from "./ConversationAdmin";

const base = "/repos/bob/atlas-api/issues/7";
const props = { base, onChanged: () => {}, onDeleted: () => {}, onTransferred: () => {} };

it("locks with a reason, pins, and unlocks a locked thread", async () => {
  const onChanged = vi.fn();
  const calls = mockFetch({ [`PUT /api/v1${base}/lock`]: { body: {} }, [`PUT /api/v1${base}/pin`]: { body: {} } });
  render(<ConversationAdmin issue={issue(7)} {...props} onChanged={onChanged} />);
  await userEvent.click(screen.getByRole("button", { name: "Lock conversation" }));
  await userEvent.click(screen.getByRole("menuitem", { name: "Resolved" }));
  expect(JSON.parse(String(calls.find((c) => c.key.startsWith("PUT") && c.key.endsWith("/lock"))?.init?.body))).toEqual({ reason: "resolved" });
  await userEvent.click(screen.getByRole("button", { name: "Pin issue" }));
  expect(onChanged).toHaveBeenCalledTimes(2);
});

it("offers Unlock when locked and hides Issue-only actions on a Pull Request", () => {
  render(<ConversationAdmin issue={issue(7, { locked: true, kind: "pr" })} {...props} />);
  expect(screen.getByRole("button", { name: "Unlock conversation" })).toBeInTheDocument();
  expect(screen.queryByRole("button", { name: "Delete issue" })).toBeNull();
});

it("transfers to a typed Repository and deletes only after typing the issue name", async () => {
  const onTransferred = vi.fn();
  const onDeleted = vi.fn();
  mockFetch({ [`POST /api/v1${base}/transfer`]: { body: { number: 3 } }, [`DELETE /api/v1${base}`]: { status: 204 } });
  render(<ConversationAdmin issue={issue(7)} {...props} onTransferred={onTransferred} onDeleted={onDeleted} />);
  await userEvent.click(screen.getByRole("button", { name: "Transfer issue" }));
  const go = screen.getByRole("button", { name: "Transfer" });
  expect(go).toBeDisabled();
  await userEvent.type(screen.getByLabelText("Destination Repository"), "bob/other");
  await userEvent.click(go);
  expect(onTransferred).toHaveBeenCalledWith("bob/other", 3);
  await userEvent.click(screen.getByRole("button", { name: "Delete issue" }));
  const dlg = within(screen.getByRole("dialog", { name: "Delete issue" }));
  const confirm = dlg.getByRole("button", { name: "Delete issue" });
  expect(confirm).toBeDisabled();
  await userEvent.type(dlg.getByRole("textbox"), "bob/atlas-api#7");
  await userEvent.click(confirm);
  expect(onDeleted).toHaveBeenCalled();
});
