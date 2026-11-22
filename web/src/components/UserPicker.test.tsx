import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { mockFetch } from "../test-utils/mockFetch";
import { UserPicker } from "./UserPicker";

const users = [{ id: "1", username: "sarah", display_name: "Sarah Mitchell" }, { id: "2", username: "samantha", display_name: "Samantha Lee" }];
function Host({ exclude }: { exclude?: string[] }) {
  const [v, setV] = useState("");
  return <><UserPicker value={v} onChange={setV} label="Username" exclude={exclude} /><output>{v}</output></>;
}

it("suggests users while typing and fills the field when one is clicked", async () => {
  const calls = mockFetch({ "GET /api/v1/users": { body: { users } } });
  render(<Host />);
  await userEvent.type(screen.getByRole("combobox", { name: "Username" }), "sa");
  const opt = await screen.findByRole("option", { name: /samantha/ });
  expect(screen.getByRole("option", { name: /sarah/ })).toBeInTheDocument();
  expect(calls.some((c) => c.key === "GET /api/v1/users")).toBe(true);
  await userEvent.click(opt);
  expect(screen.getByRole("combobox")).toHaveValue("samantha");
  expect(screen.queryByRole("listbox")).toBeNull();
});

it("picks with the keyboard and closes on Escape", async () => {
  mockFetch({ "GET /api/v1/users": { body: { users } } });
  render(<Host />);
  const box = screen.getByRole("combobox");
  await userEvent.type(box, "sa");
  await screen.findByRole("listbox");
  await userEvent.keyboard("{ArrowDown}{Enter}");
  expect(box).toHaveValue("samantha");
  await userEvent.type(box, "x");
  await userEvent.keyboard("{Escape}");
  expect(screen.queryByRole("listbox")).toBeNull();
});

it("hides excluded users and works as plain text when the search fails", async () => {
  mockFetch({ "GET /api/v1/users": { body: { users } } });
  const { unmount } = render(<Host exclude={["sarah"]} />);
  await userEvent.type(screen.getByRole("combobox"), "sa");
  await screen.findByRole("option", { name: /samantha/ });
  expect(screen.queryByRole("option", { name: /sarah/ })).toBeNull();
  unmount();
  mockFetch({ "GET /api/v1/users": { status: 500, body: {} } });
  render(<Host />);
  await userEvent.type(screen.getByRole("combobox"), "zz");
  expect(screen.getByRole("combobox")).toHaveValue("zz");
  expect(screen.queryByRole("listbox")).toBeNull();
});
