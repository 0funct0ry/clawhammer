import { render, screen } from "@testing-library/react";
import { mockFetch } from "../../test-utils/mockFetch";
import { QuotaGauges } from "./QuotaGauges";

it("shows usage against limits and 'unlimited' for 0", async () => {
  mockFetch({ "GET /api/v1/agents/scout/quota": { body: { tier: "act", quota: [
    { name: "pushes_per_hour", used: 29, limit: 30, window: "1h" }, { name: "open_prs", used: 1, limit: 0, window: "now" }] } } });
  render(<QuotaGauges slug="scout" />);
  expect(await screen.findByText("29 / 30")).toBeInTheDocument();
  expect(screen.getByText("1 / unlimited")).toBeInTheDocument();
  expect(screen.getAllByRole("meter")).toHaveLength(1);
  expect(screen.getByText("tier act")).toBeInTheDocument();
});

it("renders nothing when quotas are unavailable", async () => {
  mockFetch({});
  const { container } = render(<QuotaGauges slug="scout" />);
  await new Promise((r) => setTimeout(r, 10));
  expect(container).toBeEmptyDOMElement();
});
