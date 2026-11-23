import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { InlineComposer } from "./InlineComposer";

const setup = () => {
  const onSubmit = vi.fn();
  const onCancel = vi.fn();
  render(<InlineComposer owner="o" repo="r" label="a.go:3" initial="old line" onSubmit={onSubmit} onCancel={onCancel} />);
  return { onSubmit, onCancel };
};

it("inserts a suggestion fence with the selected lines", async () => {
  setup();
  await userEvent.click(screen.getByText("± Add suggestion"));
  expect((screen.getByLabelText("Comment on a.go:3") as HTMLTextAreaElement).value).toBe("```suggestion\nold line\n```\n");
});

it("buffers into the review or posts a single comment", async () => {
  const { onSubmit } = setup();
  const add = screen.getByText("Add review comment");
  expect(add).toBeDisabled();
  await userEvent.type(screen.getByLabelText("Comment on a.go:3"), "nit");
  await userEvent.click(add);
  expect(onSubmit).toHaveBeenLastCalledWith("nit", false);
  await userEvent.click(screen.getByText("Add single comment"));
  expect(onSubmit).toHaveBeenLastCalledWith("nit", true);
});

it("cancels", async () => {
  const { onCancel } = setup();
  await userEvent.click(screen.getByText("Cancel"));
  expect(onCancel).toHaveBeenCalled();
});
