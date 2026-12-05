import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { mockFetch } from "../test-utils/mockFetch";
import { AgentHoverCard } from "./AgentHoverCard";

it("shows client, model and Sponsor on hover and fetches once", async () => {
  const calls = mockFetch({ "GET /api/v1/principals/scout": { body: { kind: "agent", slug: "scout", sponsor: "daniel", client: "claude-code", provider: "anthropic", model: "claude", paused: false } } });
  render(<AgentHoverCard slug="scout"><button>chip</button></AgentHoverCard>);
  expect(screen.queryByRole("tooltip")).toBeNull();
  await userEvent.hover(screen.getByText("chip"));
  expect(await screen.findByText("sponsored by @daniel")).toBeInTheDocument();
  expect(screen.getByText(/claude-code · anthropic\/claude/)).toBeInTheDocument();
  await userEvent.unhover(screen.getByText("chip"));
  expect(screen.queryByRole("tooltip")).toBeNull();
  await userEvent.hover(screen.getByText("chip"));
  expect(calls.filter((c) => c.key.startsWith("GET")).length).toBe(1);
});

it("falls back to the handle when the lookup fails", async () => {
  mockFetch({});
  render(<AgentHoverCard slug="ghost"><button>chip</button></AgentHoverCard>);
  await userEvent.hover(screen.getByText("chip"));
  expect(await screen.findByRole("tooltip")).toHaveTextContent("@ghost");
});
