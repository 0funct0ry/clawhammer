import { render, screen } from "@testing-library/react";
import { Tooltip } from "./Tooltip";

it("contains tooltip text", () => {
  render(<Tooltip text="hint"><button>x</button></Tooltip>);
  expect(screen.getByRole("tooltip")).toHaveTextContent("hint");
});
