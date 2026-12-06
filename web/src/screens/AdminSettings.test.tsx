import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { mockFetch } from "../test-utils/mockFetch";
import { AdminSettings } from "./AdminSettings";

const settings = { registration: "open", org_creation: "everyone", agents_enabled: false, restart_required: false };

it("loads the settings and saves a change, noting that agents need a restart", async () => {
  const calls = mockFetch({
    "GET /api/v1/admin/settings": { body: settings },
    "PUT /api/v1/admin/settings": (init) => ({ body: { ...settings, ...JSON.parse(String(init?.body)), restart_required: true } }),
  });
  render(<AdminSettings />);
  const reg = await screen.findByRole("combobox", { name: "Registration" });
  await userEvent.click(reg);
  await userEvent.click(await screen.findByRole("option", { name: /Invite only/ }));
  await userEvent.click(screen.getByRole("combobox", { name: "Agent features" }));
  await userEvent.click(await screen.findByRole("option", { name: "On" }));
  await userEvent.click(screen.getByRole("button", { name: "Save settings" }));
  await waitFor(() => expect(screen.getByText("Saved")).toBeInTheDocument());
  const put = calls.find((c) => c.key.startsWith("PUT"))!;
  expect(JSON.parse(String(put.init?.body))).toMatchObject({ registration: "invite", agents_enabled: true });
  expect(screen.getByText(/Restart required/)).toBeInTheDocument();
});

it("shows the server's error when saving fails", async () => {
  mockFetch({ "GET /api/v1/admin/settings": { body: settings }, "PUT /api/v1/admin/settings": { status: 422, body: { rule: "settings.registration", title: "registration must be open, invite or closed" } } });
  render(<AdminSettings />);
  await userEvent.click(await screen.findByRole("button", { name: "Save settings" }));
  expect(await screen.findByText(/registration must be/)).toBeInTheDocument();
});
