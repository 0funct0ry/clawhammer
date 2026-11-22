import { render, screen } from "@testing-library/react";
import { Markdown } from "./Markdown";

it("wraps prose in the md container", () => {
  render(<Markdown><h2>atlas-api</h2></Markdown>);
  expect(screen.getByText("atlas-api").parentElement).toHaveClass("md");
});

it("renders server-sanitised html", () => {
  const { container } = render(<Markdown html="<h1>Title</h1><p>body</p>" />);
  expect(container.querySelector(".md h1")).toHaveTextContent("Title");
});
