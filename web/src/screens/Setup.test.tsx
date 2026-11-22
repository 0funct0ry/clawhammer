import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { Setup } from "./Setup";
import { Router } from "../router/Router";
import { sessionStore } from "../lib/session";
import { mockFetch } from "../test-utils/mockFetch";

const user = { id: "1", username: "boss", display_name: "boss", is_site_admin: true, created_at: "" };
const fill = () => {
  fireEvent.change(screen.getByLabelText("Username"), { target: { value: "boss" } });
  fireEvent.change(screen.getByLabelText("Email"), { target: { value: "b@x.io" } });
  fireEvent.change(screen.getByLabelText("Password"), { target: { value: "long enough pw" } });
  fireEvent.click(screen.getByRole("button", { name: "Finish setup" }));
};

it("posts the setup form and signs the admin in", async () => {
  const calls = mockFetch({ "POST /api/v1/setup": { status: 201, body: { user, csrf: "c" } } });
  render(<Router><Setup /></Router>);
  fill();
  await waitFor(() => expect(sessionStore.get().status).toBe("authed"));
  expect(JSON.parse(calls[0]!.init!.body as string)).toMatchObject({ username: "boss", email: "b@x.io", password: "long enough pw" });
});

it("shows the server's validation error", async () => {
  mockFetch({ "POST /api/v1/setup": { status: 422, body: { rule: "password.too_short", detail: "password must be at least 10 characters" } } });
  render(<Router><Setup /></Router>);
  fill();
  expect(await screen.findByRole("alert")).toHaveTextContent("at least 10 characters");
});
