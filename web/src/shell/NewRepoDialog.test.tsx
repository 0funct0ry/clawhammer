import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { NewRepoDialog } from "./NewRepoDialog";

it("enables Create once a name is typed and picks visibility", async () => {
  render(<NewRepoDialog open onClose={() => {}} />);
  expect(screen.getByRole("button", { name: "Create Repository" })).toBeDisabled();
  await userEvent.type(screen.getByLabelText("Name"), "orbit");
  await userEvent.click(screen.getByRole("radio", { name: "public" }));
  expect(screen.getByRole("radio", { name: "public" })).toHaveClass("on");
  expect(screen.getByRole("button", { name: "Create Repository" })).toBeEnabled();
});
