import { fireEvent, render } from "@testing-library/react";
import { vi } from "vitest";
import { CodeView } from "./CodeView";

it("numbers lines, highlights a line and colours tokens", () => {
  const { container } = render(<CodeView code={"package retry\n\nfunc x() {}\n"} lang="go" hl={[3]} />);
  expect(container.querySelectorAll("tr")).toHaveLength(3);
  expect(container.querySelector("#L3")).toHaveClass("hl");
  expect(container.querySelector(".k")).toHaveTextContent("package");
});

it("renders server-highlighted lines and reports line clicks", () => {
  const onLine = vi.fn();
  const { container } = render(<CodeView htmlLines={['<span class="k">package</span> a', ""]} hl={[1]} onLine={onLine} />);
  expect(container.querySelector(".lc .k")).toHaveTextContent("package");
  fireEvent.click(container.querySelectorAll("td.ln")[1], { shiftKey: true });
  expect(onLine).toHaveBeenCalledWith(2, true);
});
