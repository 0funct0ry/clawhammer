import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, it } from "vitest";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { Transfers } from "./Transfers";

const t = { id: "t1", repo: "sarah/atlas", from_owner: "sarah", to: "daniel", to_kind: "user", status: "pending", expires_at: "2026-12-05T00:00:00Z" };

it("lists incoming requests and accepts one", async () => {
  const calls = mockFetch({ "GET /api/v1/user/transfers": { body: { transfers: [t] } }, "POST /api/v1/repos/sarah/atlas/transfer/accept": { body: {} } });
  render(<Router><Transfers /></Router>);
  expect(await screen.findByText("sarah/atlas")).toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: "Accept" }));
  await waitFor(() => expect(calls.some((c) => c.key === "POST /api/v1/repos/sarah/atlas/transfer/accept")).toBe(true));
});

it("shows an empty state", async () => {
  mockFetch({ "GET /api/v1/user/transfers": { body: { transfers: [] } } });
  render(<Router><Transfers /></Router>);
  expect(await screen.findByText("No transfer requests")).toBeInTheDocument();
});
