import { render, screen } from "@testing-library/react";
import { mockFetch } from "../../test-utils/mockFetch";
import { PolicyDenialFeed } from "./PolicyDenialFeed";

it("lists denials with agent, rule and path", async () => {
  mockFetch({ "GET /api/v1/repos/acme/api/policy/denials": { body: { denials: [{ at: "2026-12-05T10:00:00Z", agent: "scout", rule: "policy.path.protected", subject: "Dockerfile" }] } } });
  render(<PolicyDenialFeed owner="acme" repo="api" />);
  expect(await screen.findByText("policy.path.protected")).toBeInTheDocument();
  expect(screen.getByText("Dockerfile")).toBeInTheDocument();
  expect(screen.getByText("scout")).toBeInTheDocument();
});

it("says so when nothing was refused", async () => {
  mockFetch({ "GET /api/v1/repos/acme/api/policy/denials": { body: { denials: [] } } });
  render(<PolicyDenialFeed owner="acme" repo="api" />);
  expect(await screen.findByText(/No Agent has been refused/)).toBeInTheDocument();
});
