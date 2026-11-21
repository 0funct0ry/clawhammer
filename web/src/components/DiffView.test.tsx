import { render, screen } from "@testing-library/react";
import { DiffView } from "./DiffView";

it("tints rows, marks words and injects content after a line", () => {
  const { container } = render(
    <DiffView path="a.go" adds={1} dels={1} rows={[["h", "", "", "@@"], ["d", 1, "", "x <w>old</w>"], ["a", "", 1, "y"]]} after={(n) => (n === 1 ? <div>thread</div> : null)} />,
  );
  expect(container.querySelector("tr.a")).toHaveTextContent("+y");
  expect(container.querySelector("tr.d .w")).toHaveTextContent("old");
  expect(screen.getByText("thread")).toBeInTheDocument();
});
