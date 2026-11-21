import { render } from "@testing-library/react";
import { Icon } from "./Icon";

it("renders a decorative svg by default", () => {
  const { container } = render(<Icon name="home" size={20} />);
  const svg = container.querySelector("svg")!;
  expect(svg).toHaveAttribute("aria-hidden", "true");
  expect(svg).toHaveAttribute("width", "20");
});
