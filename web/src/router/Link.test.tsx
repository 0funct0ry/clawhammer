import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Router } from "./Router";
import { Link } from "./Link";
import { usePath } from "./hooks";

function Where() {
  return <span data-testid="p">{usePath()}</span>;
}

it("navigates without reload", async () => {
  render(<Router><Link to="/x/y">go</Link><Where /></Router>);
  await userEvent.click(screen.getByText("go"));
  expect(screen.getByTestId("p")).toHaveTextContent("/x/y");
});
