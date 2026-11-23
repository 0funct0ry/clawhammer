import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { mockFetch } from "../test-utils/mockFetch";
import { EMPTY_RULES } from "../lib/protection";
import { ProtectionPanel } from "./ProtectionPanel";

const rule = { id: "1", kind: "branch", pattern: "main", rules: { ...EMPTY_RULES, require_pr: true, required_approvals: 1 } };

it("lists rules with a summary of what they enforce", async () => {
  mockFetch({ "GET /api/v1/repos/daniel/atlas/protection": { body: { rules: [rule] } } });
  render(<ProtectionPanel owner="daniel" repo="atlas" />);
  expect(await screen.findByText("main")).toBeInTheDocument();
  expect(screen.getByText("require Pull Request, 1 approval")).toBeInTheDocument();
});

it("removes a rule", async () => {
  let rules = [rule];
  const calls = mockFetch({
    "GET /api/v1/repos/daniel/atlas/protection": () => ({ body: { rules } }),
    "DELETE /api/v1/repos/daniel/atlas/protection/1": () => { rules = []; return { status: 204 }; },
  });
  render(<ProtectionPanel owner="daniel" repo="atlas" />);
  await userEvent.click(await screen.findByRole("button", { name: "Remove main" }));
  expect(await screen.findByText("No protection rules")).toBeInTheDocument();
  expect(calls.some((c) => c.key === "DELETE /api/v1/repos/daniel/atlas/protection/1")).toBe(true);
});

it("shows the pattern preview and adds a rule", async () => {
  const calls = mockFetch({
    "GET /api/v1/repos/daniel/atlas/protection": { body: { rules: [] } },
    "GET /api/v1/repos/daniel/atlas/protection/preview": { body: { matches: ["release/1.0"] } },
    "POST /api/v1/repos/daniel/atlas/protection": { status: 201, body: {} },
  });
  render(<ProtectionPanel owner="daniel" repo="atlas" />);
  await userEvent.click(await screen.findByRole("button", { name: "Add rule" }));
  await userEvent.type(screen.getByLabelText("Pattern"), "release/*");
  expect(await screen.findByText("matches release/1.0")).toBeInTheDocument();
  await userEvent.click(screen.getByLabelText("Block force pushes"));
  await userEvent.click(screen.getAllByRole("button", { name: "Add rule" }).at(-1)!);
  expect(calls.some((c) => c.key === "POST /api/v1/repos/daniel/atlas/protection")).toBe(true);
});

it("surfaces the server's refusal", async () => {
  mockFetch({ "GET /api/v1/repos/daniel/atlas/protection": { status: 403, body: { rule: "protection.admin_required", detail: "you need admin access" } } });
  render(<ProtectionPanel owner="daniel" repo="atlas" />);
  expect(await screen.findByRole("alert")).toHaveTextContent("admin access");
});
