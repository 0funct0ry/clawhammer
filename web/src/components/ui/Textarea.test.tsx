import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Textarea } from "./Textarea";

it("accepts multi-line text", async () => {
  render(<Textarea aria-label="body" />);
  await userEvent.type(screen.getByLabelText("body"), "a{Enter}b");
  expect(screen.getByLabelText("body")).toHaveValue("a\nb");
});
