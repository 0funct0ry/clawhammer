import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { mockFetch } from "../test-utils/mockFetch";
import { SettingsPolicy } from "./SettingsPolicy";

const defaults = { tier: "suggest", quota: { pushes_per_hour: 30 }, paths: { allow: ["src/**"], protected: [], deny: [] } };
const base = (document: string, version: number) => ({ body: { scope: "repo", version, document, effective: { ...defaults, tier: document === "{}" ? "suggest" : "act" }, defaults } });

it("shows the empty state copy and saves only what differs from the defaults with If-Match", async () => {
  const calls = mockFetch({
    "GET /api/v1/repos/acme/api/policy": base("{}", 0),
    "PUT /api/v1/repos/acme/api/policy": { body: {} },
    "GET /api/v1/repos/acme/api/policy/denials": { body: { denials: [] } },
  });
  render(<SettingsPolicy owner="acme" repo="api" />);
  expect(await screen.findByText(/No Autonomy Policy\. Agents follow the instance default policy/)).toBeInTheDocument();
  await userEvent.click(screen.getByRole("radio", { name: "Act" }));
  await userEvent.click(screen.getByRole("button", { name: "Save policy" }));
  const put = calls.find((c) => c.key.startsWith("PUT"))!;
  expect(JSON.parse(String(put.init?.body))).toEqual({ tier: "act" });
  expect((put.init?.headers as Record<string, string>)["If-Match"]).toBe("0");
});

it("validates the TOML view and blocks saving until it parses", async () => {
  mockFetch({ "GET /api/v1/repos/acme/api/policy": base('{"tier":"act"}', 2), "GET /api/v1/repos/acme/api/policy/denials": { body: { denials: [] } } });
  render(<SettingsPolicy owner="acme" repo="api" />);
  await userEvent.click(await screen.findByRole("button", { name: "TOML" }));
  const ta = screen.getByLabelText("Policy (TOML)");
  expect(ta).toHaveValue('tier = "act"\n');
  await userEvent.clear(ta);
  await userEvent.type(ta, "tier = act");
  expect(screen.getByRole("alert")).toHaveTextContent("line 1");
  expect(screen.getByRole("button", { name: "Save policy" })).toBeDisabled();
});

it("offers a reload when the version moved (412)", async () => {
  mockFetch({
    "GET /api/v1/repos/acme/api/policy": base("{}", 0),
    "PUT /api/v1/repos/acme/api/policy": { status: 412, body: { rule: "policy.version_conflict", detail: "changed" } },
    "GET /api/v1/repos/acme/api/policy/denials": { body: { denials: [] } },
  });
  render(<SettingsPolicy owner="acme" repo="api" />);
  await userEvent.click(await screen.findByRole("radio", { name: "Act" }));
  await userEvent.click(screen.getByRole("button", { name: "Save policy" }));
  expect(await screen.findByText(/changed since you opened it/)).toBeInTheDocument();
});
