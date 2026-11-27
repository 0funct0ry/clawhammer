import { render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { mockFetch } from "../test-utils/mockFetch";
import { AddProtectionDialog } from "./AddProtectionDialog";

it("previews what the rule blocks as restrictions are chosen", async () => {
  mockFetch({ "GET /api/v1/repos/acme/atlas/protection/preview": { body: { matches: ["main"] } } });
  render(<AddProtectionDialog open owner="acme" repo="atlas" onClose={() => {}} onAdded={() => {}} />);
  expect(screen.getByText(/Nothing yet/)).toBeInTheDocument();
  await userEvent.click(screen.getByLabelText("Block force pushes"));
  const list = screen.getByRole("list", { name: "What this rule blocks" });
  expect(within(list).getByText("Force pushes that rewrite history")).toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: "Tags" }));
  expect(within(screen.getByRole("list", { name: "What this rule blocks" })).queryByText(/Merging/)).toBeNull();
});
