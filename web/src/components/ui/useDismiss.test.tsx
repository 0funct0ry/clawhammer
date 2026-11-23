import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useRef } from "react";
import { useDismiss } from "./useDismiss";

function Probe({ onDismiss, active = true }: { onDismiss: () => void; active?: boolean }) {
  const ref = useRef<HTMLDivElement>(null);
  useDismiss([ref], active, onDismiss);
  return <div><div ref={ref}>inside</div><span>outside</span></div>;
}

it("dismisses on Escape and outside click, not inside", async () => {
  const fn = vi.fn();
  render(<Probe onDismiss={fn} />);
  await userEvent.click(screen.getByText("inside"));
  expect(fn).not.toHaveBeenCalled();
  await userEvent.click(screen.getByText("outside"));
  expect(fn).toHaveBeenCalledTimes(1);
  await userEvent.keyboard("{Escape}");
  expect(fn).toHaveBeenCalledTimes(2);
});
it("does nothing when inactive", async () => {
  const fn = vi.fn();
  render(<Probe onDismiss={fn} active={false} />);
  await userEvent.keyboard("{Escape}");
  expect(fn).not.toHaveBeenCalled();
});
