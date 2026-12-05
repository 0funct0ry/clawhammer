import { render, waitFor } from "@testing-library/react";
import { setShowAgents } from "../lib/agentFeatures";
import { mockFetch } from "../test-utils/mockFetch";
import { AuthoredWith } from "./AuthoredWith";

it("names the Agent and its client", async () => {
  setShowAgents(true);
  mockFetch({ "GET /api/v1/principals/scout": { body: { kind: "agent", slug: "scout", client: "claude-code" } } });
  const { container } = render(<AuthoredWith slug="scout" />);
  await waitFor(() => expect(container).toHaveTextContent("Authored with SCscout (claude-code)"));
});

it("renders nothing when agent features are off", () => {
  setShowAgents(false);
  mockFetch({});
  const { container } = render(<AuthoredWith slug="scout" />);
  expect(container).toBeEmptyDOMElement();
  setShowAgents(true);
});
