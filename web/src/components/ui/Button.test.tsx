import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Button, type ButtonVariant } from "./Button";

const all: ButtonVariant[] = ["default", "secondary", "outline", "ghost", "destructive", "destructive-outline", "success", "agent", "link"];

it.each(all)("renders variant %s", (v) => {
  render(<Button variant={v}>go</Button>);
  expect(screen.getByRole("button", { name: "go" })).toBeInTheDocument();
});

it("applies size classes", () => {
  render(<Button size="lg">big</Button>);
  expect(screen.getByRole("button")).toHaveClass("h-10");
});

it("loading disables and sets aria-busy", async () => {
  const fn = vi.fn();
  render(<Button loading onClick={fn}>save</Button>);
  const b = screen.getByRole("button");
  expect(b).toBeDisabled();
  expect(b).toHaveAttribute("aria-busy", "true");
  await userEvent.click(b);
  expect(fn).not.toHaveBeenCalled();
});

it("defaults to type=button and fires onClick", async () => {
  const fn = vi.fn();
  render(<Button onClick={fn}>x</Button>);
  expect(screen.getByRole("button")).toHaveAttribute("type", "button");
  await userEvent.click(screen.getByRole("button"));
  expect(fn).toHaveBeenCalled();
});
