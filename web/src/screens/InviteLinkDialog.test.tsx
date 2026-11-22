import { fireEvent, render, screen } from "@testing-library/react";
import { vi } from "vitest";
import { InviteLinkDialog } from "./InviteLinkDialog";

it("shows the link, copies it and closes", () => {
  const writeText = vi.fn().mockResolvedValue(undefined);
  Object.defineProperty(navigator, "clipboard", { configurable: true, value: { writeText } });
  const onClose = vi.fn();
  render(<InviteLinkDialog link="http://x/register?invite=abc" onClose={onClose} />);
  expect(screen.getByLabelText("Invite URL")).toHaveValue("http://x/register?invite=abc");
  fireEvent.click(screen.getByText("Copy link"));
  expect(writeText).toHaveBeenCalledWith("http://x/register?invite=abc");
  fireEvent.click(screen.getByText("Done"));
  expect(onClose).toHaveBeenCalled();
});

it("renders nothing when there is no link", () => {
  render(<InviteLinkDialog link={null} onClose={() => {}} />);
  expect(screen.queryByRole("dialog")).toBeNull();
});
