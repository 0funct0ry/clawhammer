import { render } from "@testing-library/react";
import { Brand } from "./Brand";

it("draws the bolt", () => {
  const { container } = render(<Brand />);
  expect(container.querySelectorAll("path")).toHaveLength(1);
});
