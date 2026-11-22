import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { vi } from "vitest";
import { CopyField } from "./CopyField";

it("shows the value read-only and copies it", async () => {
  const writeText = vi.fn().mockResolvedValue(undefined);
  Object.defineProperty(navigator, "clipboard", { value: { writeText }, configurable: true });
  render(<CopyField label="HTTP URL" value="http://h/o/r.git" />);
  expect(screen.getByLabelText("HTTP URL")).toHaveValue("http://h/o/r.git");
  expect(screen.getByLabelText("HTTP URL")).toHaveAttribute("readonly");
  await userEvent.click(screen.getByRole("button", { name: "Copy HTTP URL" }));
  expect(writeText).toHaveBeenCalledWith("http://h/o/r.git");
});
