import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { mockFetch } from "../test-utils/mockFetch";
import { VisibilityDialog } from "./VisibilityDialog";

it("only enables the change after picking a different visibility, then PATCHes", async () => {
  const calls = mockFetch({ "PATCH /api/v1/repos/acme/atlas": { body: {} } });
  const onChanged = vi.fn();
  render(<VisibilityDialog open owner="acme" repo="atlas" current="private" onClose={() => {}} onChanged={onChanged} />);
  expect(screen.getByRole("button", { name: "Make private" })).toBeDisabled();
  await userEvent.click(screen.getByRole("radio", { name: "internal" }));
  expect(screen.getByText(/Any signed-in User/)).toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: "Make internal" }));
  await vi.waitFor(() => expect(onChanged).toHaveBeenCalledWith("internal"));
  expect(JSON.parse(String(calls[0].init?.body))).toEqual({ visibility: "internal" });
});

it("shows the server's refusal", async () => {
  mockFetch({ "PATCH /api/v1/repos/acme/atlas": { status: 403, body: { rule: "repo.admin_required", detail: "you need admin rights" } } });
  render(<VisibilityDialog open owner="acme" repo="atlas" current="private" onClose={() => {}} onChanged={() => {}} />);
  await userEvent.click(screen.getByRole("radio", { name: "public" }));
  await userEvent.click(screen.getByRole("button", { name: "Make public" }));
  expect(await screen.findByRole("alert")).toHaveTextContent("admin rights");
});
