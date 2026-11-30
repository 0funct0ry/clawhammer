import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { mockFetch } from "../test-utils/mockFetch";
import { SettingsNotifications } from "./SettingsNotifications";

it("loads the matrix, saves a Web toggle, and keeps Email disabled", async () => {
  const calls = mockFetch({
    "GET /api/v1/user/notification_settings": { body: { reasons: { mention: true, author: false } } },
    "PUT /api/v1/user/notification_settings": { body: { reasons: {} } },
  });
  render(<SettingsNotifications />);
  const mention = await screen.findByRole("switch", { name: "You were mentioned on the web" });
  expect(mention).toBeChecked();
  expect(screen.getByRole("switch", { name: "You were mentioned by email" })).toBeDisabled();
  await userEvent.click(mention);
  await waitFor(() => expect(calls.some((c) => c.key === "PUT /api/v1/user/notification_settings")).toBe(true));
  expect(JSON.parse(String(calls.find((c) => c.key.startsWith("PUT"))!.init?.body))).toEqual({ reasons: { mention: false } });
  expect(screen.getByText("Email arrives in v1.1.")).toBeInTheDocument();
});
