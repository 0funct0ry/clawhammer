import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Router } from "../router/Router";
import { mockFetch } from "../test-utils/mockFetch";
import { signInAs } from "../test-utils/session";
import { ContextSwitcher } from "./ContextSwitcher";

it("switches between you and an Organization", async () => {
  signInAs();
  mockFetch({ "GET /api/v1/orgs": { body: { orgs: [{ id: "O1", slug: "acme", display_name: "Acme", description: "", member_create: true, created_at: "" }] } } });
  const onChange = vi.fn();
  render(<Router><ContextSwitcher value="me" onChange={onChange} /></Router>);
  await userEvent.click(screen.getByRole("button", { name: "Dashboard context" }));
  await userEvent.click(await screen.findByRole("menuitemcheckbox", { name: "acme" }));
  expect(onChange).toHaveBeenCalledWith("acme");
});
