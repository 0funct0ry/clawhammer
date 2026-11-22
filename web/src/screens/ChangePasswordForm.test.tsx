import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { ChangePasswordForm } from "./ChangePasswordForm";
import { mockFetch } from "../test-utils/mockFetch";

const fill = (c: string, n: string, a: string) => {
  fireEvent.change(screen.getByLabelText("Current password"), { target: { value: c } });
  fireEvent.change(screen.getByLabelText("New password"), { target: { value: n } });
  fireEvent.change(screen.getByLabelText("Repeat new password"), { target: { value: a } });
  fireEvent.click(screen.getByRole("button", { name: "Change password" }));
};

it("rejects mismatched passwords without calling the API", async () => {
  const calls = mockFetch({});
  render(<ChangePasswordForm />);
  fill("old", "new password 1", "different");
  expect(await screen.findByRole("alert")).toHaveTextContent("do not match");
  expect(calls).toHaveLength(0);
});

it("sends current and new password and clears the form", async () => {
  const calls = mockFetch({ "PUT /api/v1/user/password": { status: 204 } });
  render(<ChangePasswordForm />);
  fill("old", "new password 1", "new password 1");
  await waitFor(() => expect(screen.getByLabelText("New password")).toHaveValue(""));
  expect(JSON.parse(calls[0]!.init!.body as string)).toEqual({ current: "old", new: "new password 1" });
});

it("shows a wrong current password", async () => {
  mockFetch({ "PUT /api/v1/user/password": { status: 401, body: { rule: "auth.invalid_credentials", detail: "current password is incorrect" } } });
  render(<ChangePasswordForm />);
  fill("bad", "new password 1", "new password 1");
  expect(await screen.findByRole("alert")).toHaveTextContent("current password is incorrect");
});
