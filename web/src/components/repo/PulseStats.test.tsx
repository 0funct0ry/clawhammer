import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import type { ActivityDoc } from "../../lib/activity";
import { PulseStats } from "./PulseStats";

const doc = { pulls_opened: 4, pulls_merged: 6, issues_opened: 5, issues_closed: 8 } as ActivityDoc;

describe("PulseStats", () => {
  it("renders the four cards with their numbers", () => {
    render(<PulseStats doc={doc} />);
    for (const [label, n] of [["Active Pull Requests", "4"], ["Merged Pull Requests", "6"], ["Opened Issues", "5"], ["Closed Issues", "8"]]) {
      expect(screen.getByText(label).parentElement).toHaveTextContent(label + n);
    }
  });
});
