import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Tooltip } from "./Tooltip";

it("shows on hover and hides on leave", async () => {
  render(<Tooltip text="Copy"><button>c</button></Tooltip>);
  await userEvent.hover(screen.getByRole("button"));
  expect(screen.getByRole("tooltip")).toHaveTextContent("Copy");
  expect(screen.getByRole("button")).toHaveAttribute("aria-describedby", screen.getByRole("tooltip").id);
  await userEvent.unhover(screen.getByRole("button"));
  expect(screen.queryByRole("tooltip")).toBeNull();
});
it("shows on focus and hides on Escape", async () => {
  render(<Tooltip text="Copy"><button>c</button></Tooltip>);
  await userEvent.tab();
  expect(screen.getByRole("tooltip")).toBeInTheDocument();
  await userEvent.keyboard("{Escape}");
  expect(screen.queryByRole("tooltip")).toBeNull();
});
