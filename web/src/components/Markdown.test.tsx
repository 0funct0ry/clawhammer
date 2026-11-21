import { render, screen } from "@testing-library/react";
import { Markdown } from "./Markdown";

it("wraps prose in the md container", () => {
  render(<Markdown><h2>atlas-api</h2></Markdown>);
  expect(screen.getByText("atlas-api").parentElement).toHaveClass("md");
});
