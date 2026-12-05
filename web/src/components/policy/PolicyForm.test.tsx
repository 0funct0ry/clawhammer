import { fireEvent, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { vi } from "vitest";
import type { PolicyDoc } from "../../lib/policy";
import { PolicyForm } from "./PolicyForm";

const value: PolicyDoc = { tier: "suggest", branches: { own_prefix: "agent/{agent}/", push_allow: ["fix/**"] }, paths: { allow: ["src/**"], protected: ["Dockerfile"], deny: [] },
  require: { human_approval_on_merge: true }, merge: { allowed: false, strategies: ["squash"], max_changed_lines: 400 }, runs: { trigger: true, secrets: false },
  quota: { api_calls_per_hour: 3000, pushes_per_hour: 30 }, runaway: { same_failure_streak: 4 } };

it("shows the effective values and reports each edit as a whole document", async () => {
  const onChange = vi.fn();
  render(<PolicyForm value={value} onChange={onChange} />);
  expect(screen.getByRole("radio", { name: "Suggest" })).toBeChecked();
  expect(screen.getByLabelText("Protected paths")).toHaveValue("Dockerfile");
  await userEvent.click(screen.getByRole("radio", { name: "Act" }));
  expect(onChange).toHaveBeenLastCalledWith({ ...value, tier: "act" });
  await userEvent.click(screen.getByRole("switch", { name: "Agents may merge" }));
  expect(onChange.mock.lastCall![0].merge).toEqual({ ...value.merge, allowed: true });
});

it("turns path lines and numbers into lists and integers", async () => {
  const onChange = vi.fn();
  render(<PolicyForm value={{ ...value, paths: { ...value.paths, deny: [] } }} onChange={onChange} />);
  fireEvent.change(screen.getByLabelText("Denied paths"), { target: { value: "a.pem\n\nb.key " } });
  expect(onChange.mock.lastCall![0].paths.deny).toEqual(["a.pem", "b.key"]);
  const n = screen.getByLabelText("Pushes per hour");
  await userEvent.clear(n);
  expect(onChange.mock.lastCall![0].quota.pushes_per_hour).toBe(0);
});
