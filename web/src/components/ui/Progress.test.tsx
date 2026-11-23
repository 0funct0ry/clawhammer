import { render, screen } from "@testing-library/react";
import { Progress } from "./Progress";

it("exposes value and clamps", () => {
  render(<Progress value={140} label="upload" />);
  expect(screen.getByRole("progressbar", { name: "upload" })).toHaveAttribute("aria-valuenow", "100");
});
it("clamps below zero", () => {
  render(<Progress value={-5} />);
  expect(screen.getByRole("progressbar")).toHaveAttribute("aria-valuenow", "0");
});
