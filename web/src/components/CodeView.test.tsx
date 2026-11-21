import { render } from "@testing-library/react";
import { CodeView } from "./CodeView";

it("numbers lines, highlights a line and colours tokens", () => {
  const { container } = render(<CodeView code={"package retry\n\nfunc x() {}\n"} lang="go" hl={[3]} />);
  expect(container.querySelectorAll("tr")).toHaveLength(3);
  expect(container.querySelector("#L3")).toHaveClass("hl");
  expect(container.querySelector(".k")).toHaveTextContent("package");
});
