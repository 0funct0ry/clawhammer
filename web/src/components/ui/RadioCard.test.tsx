import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { RadioCard } from "./RadioCard";

it("renders title/description and fires onChange", async () => {
  const fn = vi.fn();
  render(<RadioCard name="v" value="private" checked={false} onChange={fn} title="Private" description="Only you" />);
  expect(screen.getByText("Only you")).toBeInTheDocument();
  await userEvent.click(screen.getByRole("radio", { name: /Private/ }));
  expect(fn).toHaveBeenCalledWith("private");
});
