import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { MentionAutocomplete } from "./MentionAutocomplete";

it("renders nothing without suggestions", () => {
  const { container } = render(<MentionAutocomplete items={[]} onPick={() => {}} />);
  expect(container).toBeEmptyDOMElement();
});

it("calls onPick with the chosen suggestion", async () => {
  const onPick = vi.fn();
  render(<MentionAutocomplete items={[{ id: "1", label: "#12", hint: "Retry" }]} onPick={onPick} />);
  await userEvent.click(screen.getByRole("option", { name: /#12/ }));
  expect(onPick).toHaveBeenCalledWith({ id: "1", label: "#12", hint: "Retry" });
});
