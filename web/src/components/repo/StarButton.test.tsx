import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import { mockFetch } from "../../test-utils/mockFetch";
import { StarButton } from "./StarButton";

describe("StarButton", () => {
  it("stars optimistically and calls PUT", async () => {
    const calls = mockFetch({ "PUT /api/v1/user/starred/acme/demo": { status: 204 } });
    render(<StarButton owner="acme" repo="demo" stars={3} starred={false} signedIn />);
    await userEvent.click(screen.getByRole("button", { name: "Star" }));
    expect(screen.getByText("4")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "Unstar" })).toHaveAttribute("aria-pressed", "true");
    await waitFor(() => expect(calls.map((c) => c.key)).toContain("PUT /api/v1/user/starred/acme/demo"));
  });

  it("reverts when the request fails", async () => {
    mockFetch({ "PUT /api/v1/user/starred/acme/demo": { status: 500, body: { title: "boom" } } });
    render(<StarButton owner="acme" repo="demo" stars={3} starred={false} signedIn />);
    await userEvent.click(screen.getByRole("button", { name: "Star" }));
    await waitFor(() => expect(screen.getByText("3")).toBeInTheDocument());
  });

  it("is disabled when signed out", () => {
    render(<StarButton owner="acme" repo="demo" stars={3} starred={false} signedIn={false} />);
    expect(screen.getByRole("button", { name: "Star" })).toBeDisabled();
  });
});
