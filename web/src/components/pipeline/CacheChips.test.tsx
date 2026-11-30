import { render, screen } from "@testing-library/react";
import { CacheChips } from "./CacheChips";

it("shows one chip per cache with its result", () => {
  render(<CacheChips results={[{ key: "go-1", result: "hit", matched_key: "go-1", size_bytes: 2048 }, { key: "npm", result: "miss" }, { key: "x", result: "error" }]} />);
  expect(screen.getByText("go-1 · hit")).toHaveAttribute("title", "matched go-1, 2 KiB");
  expect(screen.getByText("npm · miss")).toBeInTheDocument();
  expect(screen.getByText("x · error")).toBeInTheDocument();
});
it("renders nothing without caches", () => {
  const { container } = render(<CacheChips results={[]} />);
  expect(container).toBeEmptyDOMElement();
});
