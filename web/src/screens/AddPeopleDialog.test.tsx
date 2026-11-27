import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { vi } from "vitest";
import { mockFetch } from "../test-utils/mockFetch";
import { AddPeopleDialog } from "./AddPeopleDialog";

it("grants a Team on an Organization Repository with the chosen role", async () => {
  const calls = mockFetch({ "PUT /api/v1/repos/acme/atlas/teams/backend": { status: 204 } });
  const onAdded = vi.fn();
  render(<AddPeopleDialog open base="/repos/acme/atlas" orgOwned exclude={[]} onClose={() => {}} onAdded={onAdded} />);
  expect(screen.getByRole("button", { name: "Add" })).toBeDisabled();
  await userEvent.type(screen.getByLabelText("Team"), "backend");
  await userEvent.click(screen.getByRole("radio", { name: "write" }));
  await userEvent.click(screen.getByRole("button", { name: "Add" }));
  expect(JSON.parse(String(calls.find((c) => c.key.startsWith("PUT"))!.init!.body))).toEqual({ role: "write" });
  expect(onAdded).toHaveBeenCalledWith("backend");
});
