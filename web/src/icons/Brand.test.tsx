import { render } from "@testing-library/react";
import { Brand } from "./Brand";

it("draws three paths", () => {
  const { container } = render(<Brand />);
  expect(container.querySelectorAll("path")).toHaveLength(3);
});
