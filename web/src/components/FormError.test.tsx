import { render, screen } from "@testing-library/react";
import { FormError } from "./FormError";

it("shows the message as an alert and nothing when empty", () => {
  const { rerender, container } = render(<FormError message="Nope" />);
  expect(screen.getByRole("alert")).toHaveTextContent("Nope");
  rerender(<FormError />);
  expect(container).toBeEmptyDOMElement();
});
