import { render } from "@testing-library/react";
import { PipelineSource } from "./PipelineSource";

const src = "version: 1\nname: ci\nbad: 1\n";

it("tints error lines", () => {
  const { container } = render(<PipelineSource source={src} format="yaml" errors={[{ severity: "error", code: "x", pointer: "", line: 3, col: 1, message: "m" }]} />);
  expect(container.querySelector("#L3")).toHaveClass("hl");
  expect(container.querySelector("#L2")).not.toHaveClass("hl");
});

it("flashes the jumped-to line", () => {
  const { container, rerender } = render(<PipelineSource source={src} format="yaml" errors={[]} />);
  rerender(<PipelineSource source={src} format="yaml" errors={[]} jump={{ line: 2, n: 1 }} />);
  expect(container.querySelector("#L2")).toHaveClass("flash");
});
