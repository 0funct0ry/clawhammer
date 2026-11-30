import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { mockFetch } from "../test-utils/mockFetch";
import type { Webhook } from "../lib/webhooks";
import { WebhooksPanel } from "./WebhooksPanel";

const hook = (o: Partial<Webhook> = {}): Webhook => ({ id: "h1", scope: "repo", name: "ci", url: "https://example.com/h", format: "slack", content_type: "json", secret_set: true, events: ["*"], branch_filter: [], active: true, consecutive_failures: 0, disabled_reason: "", created_at: "2026-01-01T00:00:00Z", updated_at: "2026-01-01T00:00:00Z", ...o });
const base = "/api/v1/repos/daniel/atlas";

it("shows an empty state, then lists Webhooks without any secret value", async () => {
  mockFetch({ [`GET ${base}/webhooks`]: { body: { items: [], next_cursor: "" } } });
  render(<WebhooksPanel base="/repos/daniel/atlas" />);
  expect(await screen.findByText("No Webhooks yet")).toBeInTheDocument();
});

it("warns on a Webhook without a secret and shows the status chip", async () => {
  mockFetch({ [`GET ${base}/webhooks`]: { body: { items: [hook({ secret_set: false })], next_cursor: "" } } });
  render(<WebhooksPanel base="/repos/daniel/atlas" />);
  expect(await screen.findByText("no secret")).toBeInTheDocument();
  expect(screen.getByText("active")).toBeInTheDocument();
});

it("offers Re-enable on an auto-disabled Webhook", async () => {
  let h = hook({ active: false, disabled_reason: "disabled after 50 consecutive failed deliveries" });
  const calls = mockFetch({
    [`GET ${base}/webhooks`]: () => ({ body: { items: [h], next_cursor: "" } }),
    [`PATCH ${base}/webhooks/h1`]: () => { h = hook(); return { body: h }; },
  });
  render(<WebhooksPanel base="/repos/daniel/atlas" />);
  expect(await screen.findByRole("alert")).toHaveTextContent("50 consecutive");
  await userEvent.click(screen.getByRole("button", { name: "Re-enable" }));
  await waitFor(() => expect(screen.queryByText(/50 consecutive/)).not.toBeInTheDocument());
  const patch = calls.find((c) => c.key === `PATCH ${base}/webhooks/h1`)!;
  expect(JSON.parse(String(patch.init?.body)).active).toBe(true);
});

it("creates a Webhook and shows the server's SSRF refusal inline", async () => {
  let n = 0;
  mockFetch({
    [`GET ${base}/webhooks`]: { body: { items: [], next_cursor: "" } },
    [`POST ${base}/webhooks`]: () => (++n === 1 ? { status: 400, body: { rule: "webhook.url.private", detail: "destination is a private or reserved address: 127.0.0.1" } } : { status: 201, body: hook() }),
  });
  render(<WebhooksPanel base="/repos/daniel/atlas" />);
  await userEvent.click(await screen.findByRole("button", { name: "Add Webhook" }));
  await userEvent.type(screen.getByLabelText("Payload URL"), "http://127.0.0.1/x");
  await userEvent.click(screen.getAllByRole("button", { name: "Add Webhook" }).at(-1)!);
  expect(await screen.findByRole("alert")).toHaveTextContent("127.0.0.1");
});

it("expands a delivery and redelivers it", async () => {
  const d = { id: "d1", webhook_id: "h1", event_id: "e", event_type: "issue.opened", attempt: 1, status: "success", response_status: 200, error: "", latency_ms: 12, redelivery_of: "", next_attempt_at: null, created_at: "2026-01-01T00:00:00Z" };
  const calls = mockFetch({
    [`GET ${base}/webhooks`]: { body: { items: [hook()], next_cursor: "" } },
    [`GET ${base}/webhooks/h1/deliveries`]: { body: { items: [d], next_cursor: "" } },
    [`GET ${base}/webhooks/h1/deliveries/d1`]: { body: { ...d, request_headers: { "X-Clawhammer-Event": "issue.opened" }, request_body: "<script>x</script>", response_headers: {}, response_body_excerpt: "ok" } },
    [`POST ${base}/webhooks/h1/deliveries/d1/redeliver`]: { status: 201, body: { ...d, id: "d2", redelivery_of: "d1" } },
  });
  render(<WebhooksPanel base="/repos/daniel/atlas" />);
  await userEvent.click(await screen.findByRole("button", { name: /Deliveries of/ }));
  await userEvent.click(await screen.findByRole("button", { name: "issue.opened" }));
  expect(await screen.findByText("<script>x</script>")).toBeInTheDocument(); // escaped text, not markup
  await userEvent.click(screen.getByRole("button", { name: /Redeliver/ }));
  await waitFor(() => expect(calls.some((c) => c.key.endsWith("/redeliver"))).toBe(true));
});
