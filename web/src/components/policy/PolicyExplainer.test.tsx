import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { mockFetch } from "../../test-utils/mockFetch";
import { PolicyExplainer } from "./PolicyExplainer";

it("asks the explain endpoint and shows the deciding rule per path", async () => {
  const calls = mockFetch({ "GET /api/v1/repos/acme/api/policy/explain": { body: { agent: "scout", tier: "act", allow: false, paused: false, results: [
    { subject: "Dockerfile", allow: false, rule: "policy.path.protected", match: "Dockerfile", detail: "needs a Pull Request" }] } } });
  render(<PolicyExplainer owner="acme" repo="api" />);
  expect(screen.getByRole("button", { name: "Explain" })).toBeDisabled();
  await userEvent.type(screen.getByLabelText("Agent"), "scout");
  await userEvent.type(screen.getByLabelText("Branch"), "fix/x");
  await userEvent.type(screen.getByLabelText("Paths"), "Dockerfile");
  await userEvent.click(screen.getByRole("button", { name: "Explain" }));
  expect(await screen.findByText("denied")).toBeInTheDocument();
  expect(screen.getByText("policy.path.protected")).toBeInTheDocument();
  expect(screen.getByText("needs a Pull Request")).toBeInTheDocument();
  expect(calls.length).toBe(1);
});

it("shows the server's error", async () => {
  mockFetch({ "GET /api/v1/repos/acme/api/policy/explain": { status: 403, body: { rule: "policy.admin_required", detail: "you need admin access" } } });
  render(<PolicyExplainer owner="acme" repo="api" />);
  await userEvent.type(screen.getByLabelText("Agent"), "scout");
  await userEvent.click(screen.getByRole("button", { name: "Explain" }));
  expect(await screen.findByRole("alert")).toHaveTextContent("you need admin access");
});
