import { render, screen } from "@testing-library/react";
import { AnsiText } from "./AnsiText";

it("renders colours as styles and text safely", () => {
  const { container } = render(<AnsiText text={"\x1b[31m<b>x</b>\x1b[0m done"} />);
  expect(container.querySelector("b")).toBeNull();
  expect(screen.getByText("<b>x</b>")).toHaveStyle({ color: "#cd3131" });
});

it("highlights search matches", () => {
  const { container } = render(<AnsiText text="Error: bad error" mark="error" />);
  expect(container.querySelectorAll("mark")).toHaveLength(2);
});
