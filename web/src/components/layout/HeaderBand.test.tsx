import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { HeaderBand } from "./HeaderBand";

it("renders title, description, actions and controlled tabs", async () => {
  const onTab = vi.fn();
  render(<HeaderBand title="Dashboard" description="Welcome" actions={<button>New</button>} tabs={[{ id: "a", label: "A" }, { id: "b", label: "B" }]} tab="a" onTab={onTab} />);
  expect(screen.getByRole("heading", { name: "Dashboard" })).toBeInTheDocument();
  expect(screen.getByText("Welcome")).toBeInTheDocument();
  expect(screen.getByRole("button", { name: "New" })).toBeInTheDocument();
  await userEvent.click(screen.getByRole("tab", { name: "B" }));
  expect(onTab).toHaveBeenCalledWith("b");
});
