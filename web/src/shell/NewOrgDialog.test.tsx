import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { NewOrgDialog } from "./NewOrgDialog";

it("validates the name before enabling Create", async () => {
  render(<NewOrgDialog open onClose={() => {}} />);
  const create = screen.getByRole("button", { name: "Create Organization" });
  expect(create).toBeDisabled();
  await userEvent.type(screen.getByLabelText("Organization name"), "Bad Name!");
  expect(create).toBeDisabled();
  expect(screen.getByText(/Use lowercase letters/)).toBeInTheDocument();
  await userEvent.clear(screen.getByLabelText("Organization name"));
  await userEvent.type(screen.getByLabelText("Organization name"), "acme-co");
  expect(create).toBeEnabled();
});
