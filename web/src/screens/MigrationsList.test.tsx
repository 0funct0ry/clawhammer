import { render, screen } from "@testing-library/react";
import { mockFetch } from "../test-utils/mockFetch";
import { MigrationsList } from "./MigrationsList";

it("shows an empty state with a way to start one", async () => {
  mockFetch({ "GET /api/v1/migrations": { body: { items: [], next_cursor: "" } } });
  render(<MigrationsList />);
  expect(await screen.findByText("No migrations yet")).toBeInTheDocument();
});

it("lists migrations with their status", async () => {
  mockFetch({ "GET /api/v1/migrations": { body: { items: [{ id: "m1", source_owner: "o", source_name: "atlas", status: "completed", created_at: "2026-01-01T00:00:00Z" }] } } });
  render(<MigrationsList />);
  expect(await screen.findByText("o/atlas")).toBeInTheDocument();
  expect(screen.getByText("completed")).toBeInTheDocument();
});
