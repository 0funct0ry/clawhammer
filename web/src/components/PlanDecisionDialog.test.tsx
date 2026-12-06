import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, it, vi } from "vitest";
import { PlanDecisionDialog } from "./PlanDecisionDialog";

it("renders nothing without a decision", () => {
  const { container } = render(<PlanDecisionDialog decision={null} revision={1} onClose={vi.fn()} onSubmit={vi.fn()} />);
  expect(container).toBeEmptyDOMElement();
});

it("requires a note to request changes and submits it", async () => {
  const onSubmit = vi.fn().mockResolvedValue(undefined);
  const onClose = vi.fn();
  render(<PlanDecisionDialog decision="request_changes" revision={2} onClose={onClose} onSubmit={onSubmit} />);
  const go = screen.getByRole("button", { name: "Request changes" });
  expect(go).toBeDisabled();
  await userEvent.type(screen.getByLabelText("Decision note"), "narrow it");
  await userEvent.click(go);
  expect(onSubmit).toHaveBeenCalledWith("narrow it");
  expect(onClose).toHaveBeenCalled();
});

it("shows a server error inline and stays open", async () => {
  const onClose = vi.fn();
  render(<PlanDecisionDialog decision="approve" revision={1} onClose={onClose} onSubmit={() => Promise.reject(new Error("already decided"))} />);
  await userEvent.click(screen.getByRole("button", { name: "Approve" }));
  expect(await screen.findByRole("alert")).toHaveTextContent("already decided");
  expect(onClose).not.toHaveBeenCalled();
});
