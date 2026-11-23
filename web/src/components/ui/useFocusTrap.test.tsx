import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useRef } from "react";
import { useFocusTrap } from "./useFocusTrap";

function Probe({ active }: { active: boolean }) {
  const ref = useRef<HTMLDivElement>(null);
  useFocusTrap(ref, active);
  return <div><button>outside</button><div ref={ref} tabIndex={-1}><button>one</button><button>two</button></div></div>;
}

it("focuses first item and cycles Tab and Shift-Tab", async () => {
  render(<Probe active />);
  expect(screen.getByText("one")).toHaveFocus();
  await userEvent.tab(); expect(screen.getByText("two")).toHaveFocus();
  await userEvent.tab(); expect(screen.getByText("one")).toHaveFocus();
  await userEvent.tab({ shift: true }); expect(screen.getByText("two")).toHaveFocus();
});
it("restores focus when released", () => {
  const { rerender } = render(<Probe active={false} />);
  screen.getByText("outside").focus();
  rerender(<Probe active />);
  expect(screen.getByText("one")).toHaveFocus();
  rerender(<Probe active={false} />);
  expect(screen.getByText("outside")).toHaveFocus();
});
