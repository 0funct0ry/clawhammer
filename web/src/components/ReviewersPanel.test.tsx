import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { ReviewOverview } from "../lib/reviews";
import { ReviewersPanel } from "./ReviewersPanel";

const p = (slug: string) => ({ id: slug, slug, kind: "user" });
const overview: ReviewOverview = {
  reviews: [], comments: [], decision: "approved",
  verdicts: [{ reviewer: p("mira"), state: "approved" }],
  requests: [{ reviewer: p("tom"), source: "codeowners", requested_at: "2026-01-01T00:00:00Z" }],
  owners: [{ path: "a.go", owners: ["tom"] }, { path: "b.go", owners: ["tom", "org/backend"] }],
};

it("shows verdicts, requests and code owners", () => {
  render(<ReviewersPanel overview={overview} people={[]} canRequest={false} onRequest={vi.fn()} onRemove={vi.fn()} />);
  expect(screen.getByText("Approved")).toBeInTheDocument();
  expect(screen.getByText("requested")).toBeInTheDocument();
  expect(screen.getByText("owner")).toBeInTheDocument();
  expect(screen.getByText("@tom")).toBeInTheDocument();
  expect(screen.getByText("@org/backend")).toBeInTheDocument();
  expect(screen.queryByText(/Re-request/)).toBeNull();
});

it("re-requests and removes when allowed", async () => {
  const onRequest = vi.fn(), onRemove = vi.fn();
  render(<ReviewersPanel overview={overview} people={[p("mira"), p("tom")]} canRequest onRequest={onRequest} onRemove={onRemove} />);
  await userEvent.click(screen.getByLabelText("Re-request review from mira"));
  expect(onRequest).toHaveBeenCalledWith("mira");
  await userEvent.click(screen.getByLabelText("Remove review request for tom"));
  expect(onRemove).toHaveBeenCalledWith("tom");
});

it("says so when nobody reviewed", () => {
  render(<ReviewersPanel overview={{ ...overview, verdicts: [], requests: [], owners: [] }} people={[]} canRequest={false} onRequest={vi.fn()} onRemove={vi.fn()} />);
  expect(screen.getByText("No reviews yet")).toBeInTheDocument();
});
