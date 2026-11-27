import { render, screen } from "@testing-library/react";
import { mockFetch } from "../test-utils/mockFetch";
import { AdminConfig } from "./AdminConfig";

it("shows the effective configuration read-only", async () => {
  mockFetch({ "GET /api/v1/admin/config": { body: { config: { server: { listen: ":7420" } } } } });
  render(<AdminConfig />);
  expect(await screen.findByText(/"listen"/)).toBeInTheDocument();
  expect(screen.queryByRole("textbox")).toBeNull();
});
