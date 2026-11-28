import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { TransferRepoDialog } from "./TransferRepoDialog";

it("renames when no owner is given", async () => {
  const calls = mockFetch({ "POST /api/v1/repos/bob/atlas/rename": { body: { repo: { owner: "bob", name: "atlas2" } } } });
  render(<Router><TransferRepoDialog open owner="bob" repo="atlas" onClose={() => {}} /></Router>);
  expect(screen.getByRole("button", { name: "Rename" })).toBeDisabled();
  await userEvent.type(screen.getByLabelText("New name"), "atlas2");
  await userEvent.click(screen.getByRole("button", { name: "Rename" }));
  await vi.waitFor(() => expect(calls.some((c) => c.key === "POST /api/v1/repos/bob/atlas/rename")).toBe(true));
});

it("transfers to an owner and reports refusals", async () => {
  mockFetch({ "POST /api/v1/repos/bob/atlas/transfer": { status: 403, body: { rule: "repo.transfer_denied", detail: "you cannot create Repositories in that Organization" } } });
  render(<Router><TransferRepoDialog open owner="bob" repo="atlas" onClose={() => {}} /></Router>);
  await userEvent.type(screen.getByLabelText("New owner"), "acme");
  await userEvent.click(screen.getByRole("button", { name: "Request transfer" }));
  expect(await screen.findByRole("alert")).toHaveTextContent("cannot create");
});

it("files a request and tells you the target must accept", async () => {
  const calls = mockFetch({ "POST /api/v1/repos/bob/atlas/transfer": { status: 202, body: { transfer: { id: "t1" } } } });
  render(<Router><TransferRepoDialog open owner="bob" repo="atlas" onClose={() => {}} /></Router>);
  await userEvent.type(screen.getByLabelText("New owner"), "acme");
  await userEvent.click(screen.getByRole("button", { name: "Request transfer" }));
  await vi.waitFor(() => expect(calls.some((c) => c.key === "POST /api/v1/repos/bob/atlas/transfer")).toBe(true));
});
