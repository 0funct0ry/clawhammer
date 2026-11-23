import { render, screen } from "@testing-library/react";
import { Router } from "../../router/Router";
import { mockFetch } from "../../test-utils/mockFetch";
import { Footer } from "./Footer";

it("shows the server version and the footer links", async () => {
  mockFetch({ "GET /api/v1/meta": { body: { version: "v9.9.9", commit: "x", features: { agents: false } } } });
  render(<Router><Footer /></Router>);
  expect(await screen.findByText(/v9\.9\.9/)).toBeInTheDocument();
  for (const n of ["Shortcuts", "Theme", "Docs", "API"]) expect(screen.getByText(n)).toBeInTheDocument();
});
