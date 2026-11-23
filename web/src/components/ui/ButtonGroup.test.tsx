import { render, screen } from "@testing-library/react";
import { Button } from "./Button";
import { ButtonGroup } from "./ButtonGroup";

it("groups buttons", () => {
  render(<ButtonGroup aria-label="view"><Button>Unified</Button><Button>Split</Button></ButtonGroup>);
  const g = screen.getByRole("group", { name: "view" });
  expect(g.querySelectorAll("button")).toHaveLength(2);
});
