import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it } from "vitest";
import { mockFetch } from "../../test-utils/mockFetch";
import { WatchMenu } from "./WatchMenu";

describe("WatchMenu", () => {
  it("offers the four modes and PUTs the chosen one", async () => {
    const calls = mockFetch({ "PUT /api/v1/repos/acme/demo/subscription": { body: { mode: "all" } } });
    render(<WatchMenu owner="acme" repo="demo" watchers={4} mode="" signedIn />);
    await userEvent.click(screen.getByRole("button", { name: "Watch" }));
    expect(screen.getAllByRole("menuitemcheckbox")).toHaveLength(4);
    await userEvent.click(screen.getByRole("menuitemcheckbox", { name: /All activity/ }));
    await waitFor(() => expect(calls.map((c) => c.key)).toContain("PUT /api/v1/repos/acme/demo/subscription"));
    expect(screen.getByText("5")).toBeInTheDocument();
  });

  it("choosing the current mode again stops watching", async () => {
    const calls = mockFetch({ "DELETE /api/v1/repos/acme/demo/subscription": { body: {} } });
    render(<WatchMenu owner="acme" repo="demo" watchers={4} mode="all" signedIn />);
    await userEvent.click(screen.getByRole("button", { name: "Watch" }));
    await userEvent.click(screen.getByRole("menuitemcheckbox", { name: /All activity/ }));
    await waitFor(() => expect(calls.map((c) => c.key)).toContain("DELETE /api/v1/repos/acme/demo/subscription"));
    expect(screen.getByText("3")).toBeInTheDocument();
  });

  it("is inert when signed out", () => {
    render(<WatchMenu owner="acme" repo="demo" watchers={4} mode="" signedIn={false} />);
    expect(screen.queryByRole("button", { name: "Watch" })).toBeNull();
  });
});
