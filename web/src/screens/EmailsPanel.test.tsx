import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { mockFetch } from "../test-utils/mockFetch";
import { EmailsPanel } from "./EmailsPanel";

it("adds an address, shows its token and verifies it", async () => {
  const calls = mockFetch({
    "GET /api/v1/user/emails": { body: { emails: [{ id: "", email: "a@x.io", verified: true, primary: true }, { id: "e1", email: "b@x.io", verified: false, primary: false }] } },
    "POST /api/v1/user/emails": { status: 201, body: { verification_token: "tok123" } },
    "POST /api/v1/user/emails/verify": { status: 204 },
  });
  render(<EmailsPanel />);
  expect(await screen.findByText("primary")).toBeInTheDocument();
  expect(screen.queryByRole("button", { name: "Make primary" })).toBeNull(); // unverified secondary
  await userEvent.type(screen.getByLabelText("New email address"), "c@x.io");
  await userEvent.click(screen.getByRole("button", { name: "Add email" }));
  expect(await screen.findByText("tok123")).toBeInTheDocument();
  await userEvent.type(screen.getByLabelText("Verification token"), "tok123");
  await userEvent.click(screen.getByRole("button", { name: "Verify" }));
  expect(calls.some((c) => c.key === "POST /api/v1/user/emails/verify")).toBe(true);
});
