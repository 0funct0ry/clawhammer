import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { mockFetch } from "../test-utils/mockFetch";
import { AddMirrorDialog } from "./AddMirrorDialog";

const base = "/api/v1/repos/daniel/atlas";

it("creates a pull Mirror and shows the server's refusal inline", async () => {
  const calls = mockFetch({ [`POST ${base}/mirrors`]: { status: 409, body: { rule: "mirror.repo_not_empty", detail: "a pull Mirror needs an empty Repository" } } });
  render(<AddMirrorDialog open base="/repos/daniel/atlas" onClose={() => {}} onAdded={() => {}} />);
  await userEvent.type(screen.getByLabelText("Remote URL"), "https://example.com/o/r.git");
  await userEvent.click(screen.getByRole("button", { name: "Add Mirror" }));
  expect(await screen.findByRole("alert")).toHaveTextContent("empty Repository");
  expect(JSON.parse(String(calls.find((c) => c.key.startsWith("POST"))!.init?.body))).toMatchObject({ direction: "pull", url: "https://example.com/o/r.git" });
});

it("needs an explicit confirmation for a push Mirror and shows the generated deploy key", async () => {
  mockFetch({ [`POST ${base}/mirrors`]: { status: 201, body: { id: "x", url: "ssh://git@h/o/r.git", public_key: "ssh-ed25519 AAAA test" } } });
  const added = vi.fn();
  render(<AddMirrorDialog open base="/repos/daniel/atlas" onClose={() => {}} onAdded={added} />);
  await userEvent.click(screen.getByRole("button", { name: "Direction" }));
  await userEvent.click(screen.getByRole("menuitem", { name: "Push to a remote" }));
  await userEvent.type(screen.getByLabelText("Remote URL"), "ssh://git@h/o/r.git");
  expect(screen.getByRole("button", { name: "Add Mirror" })).toBeDisabled();
  expect(screen.queryByLabelText("Access token")).toBeNull();
  await userEvent.click(screen.getByLabelText(/I understand/));
  await userEvent.click(screen.getByRole("button", { name: "Add Mirror" }));
  expect(await screen.findByDisplayValue("ssh-ed25519 AAAA test")).toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: "Done" }));
  expect(added).toHaveBeenCalled();
});
