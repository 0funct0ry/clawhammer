import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { mockFetch } from "../test-utils/mockFetch";
import { pull } from "../screens/pulls.fixtures";
import { NewPullDialog } from "./NewPullDialog";

it("prefills the template and creates the Pull Request", async () => {
  const calls = mockFetch({
    "GET /api/v1/repos/bob/atlas-api/pulls/template": { body: { body: "## Summary" } },
    "POST /api/v1/repos/bob/atlas-api/pulls": { status: 201, body: pull(4) },
  });
  const created = vi.fn();
  render(<NewPullDialog open owner="bob" repo="atlas-api" head="feat" base="main" onClose={() => {}} onCreated={created} />);
  await waitFor(() => expect(screen.getByLabelText("Pull Request body")).toHaveValue("## Summary"));
  await userEvent.type(screen.getByLabelText("Pull Request title"), "Add retry");
  await userEvent.click(screen.getByLabelText("Open as a draft"));
  await userEvent.click(screen.getByRole("button", { name: "Create draft" }));
  await waitFor(() => expect(created).toHaveBeenCalled());
  expect(JSON.parse(String(calls.find((c) => c.key.startsWith("POST"))?.init?.body))).toMatchObject({ head: "feat", base: "main", title: "Add retry", draft: true });
});

it("requires a head branch and shows server errors inline", async () => {
  mockFetch({ "POST /api/v1/repos/bob/atlas-api/pulls": { status: 422, body: { rule: "pull.no_changes", title: "x", detail: "feat has no commits that main lacks" } } });
  render(<NewPullDialog open owner="bob" repo="atlas-api" onClose={() => {}} onCreated={() => {}} />);
  await userEvent.click(screen.getByRole("button", { name: "Create Pull Request" }));
  expect(await screen.findByText("Choose a head branch.")).toBeInTheDocument();
  await userEvent.type(screen.getByLabelText("Head branch"), "feat");
  await userEvent.click(screen.getByRole("button", { name: "Create Pull Request" }));
  expect(await screen.findByText(/no commits/)).toBeInTheDocument();
});
