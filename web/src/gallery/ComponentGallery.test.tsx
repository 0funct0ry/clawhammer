import { render, screen, waitFor, within } from "@testing-library/react";
import { axe } from "vitest-axe";
import { ComponentGallery } from "./ComponentGallery";
import { sessionStore } from "../lib/session";

beforeEach(() => { sessionStore.set({ status: "authed", user: { id: "1", username: "root", display_name: "Root", is_site_admin: true, created_at: "" } }); });

it("shows every section in both themes", async () => {
  render(<ComponentGallery />);
  for (const theme of ["light", "dark"]) {
    const pane = screen.getByRole("region", { name: `${theme} theme` });
    expect(pane).toHaveAttribute("data-theme", theme);
    for (const h of ["Button", "Badge, label, kbd, status", "Inputs", "Markdown editor", "Code editor", "Alerts and feedback"]) expect(within(pane).getByText(h)).toBeInTheDocument();
  }
  await waitFor(() => expect(document.querySelectorAll(".cm-editor").length).toBe(2));
});

it.each(["light", "dark"])("has no axe violations in the %s pane", async (theme) => {
  render(<ComponentGallery />);
  await waitFor(() => expect(document.querySelectorAll(".cm-editor").length).toBe(2));
  const pane = screen.getByRole("region", { name: `${theme} theme` });
  const res = await axe(pane, { rules: { "color-contrast": { enabled: false }, region: { enabled: false } } });
  expect(res).toHaveNoViolations();
});

it("is hidden from non-admins in production builds", () => {
  vi.stubEnv("DEV", false);
  sessionStore.set({ status: "authed", user: { id: "2", username: "u", display_name: "U", is_site_admin: false, created_at: "" } });
  render(<ComponentGallery />);
  expect(screen.getByText("Not found")).toBeInTheDocument();
  vi.unstubAllEnvs();
});
