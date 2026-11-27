import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { mockFetch } from "../test-utils/mockFetch";
import { RepoPullSettingsForm } from "./RepoPullSettingsForm";

const settings = { merge_strategies: ["merge", "squash"], delete_branch_on_merge: false, template: "" };

it("saves changed strategies and the delete-branch default, and only when something changed", async () => {
  const calls = mockFetch({ "GET /api/v1/repos/acme/atlas/pulls/settings": { body: settings }, "PUT /api/v1/repos/acme/atlas/pulls/settings": { body: { ...settings, merge_strategies: ["merge"], delete_branch_on_merge: true } } });
  render(<RepoPullSettingsForm owner="acme" repo="atlas" />);
  const save = await screen.findByRole("button", { name: "Save merge settings" });
  expect(save).toBeDisabled();
  await userEvent.click(screen.getByRole("switch", { name: "Squash and merge" }));
  await userEvent.click(screen.getByRole("switch", { name: "Delete branch after merge" }));
  await userEvent.click(save);
  expect(JSON.parse(String(calls.find((c) => c.key.startsWith("PUT"))!.init!.body))).toEqual({ merge_strategies: ["merge"], delete_branch_on_merge: true, template: "" });
  expect(await screen.findByRole("button", { name: "Save merge settings" })).toBeDisabled();
});

it("shows the server's refusal to turn every strategy off", async () => {
  mockFetch({ "GET /api/v1/repos/acme/atlas/pulls/settings": { body: { ...settings, merge_strategies: ["merge"] } }, "PUT /api/v1/repos/acme/atlas/pulls/settings": { status: 422, body: { rule: "pull.no_strategy", detail: "enable at least one merge strategy" } } });
  render(<RepoPullSettingsForm owner="acme" repo="atlas" />);
  await userEvent.click(await screen.findByRole("switch", { name: "Create a merge commit" }));
  await userEvent.click(screen.getByRole("button", { name: "Save merge settings" }));
  expect(await screen.findByRole("alert")).toHaveTextContent("at least one merge strategy");
});
