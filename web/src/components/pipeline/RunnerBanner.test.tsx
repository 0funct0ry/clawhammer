import { render, screen } from "@testing-library/react";
import { RunnerBanner } from "./RunnerBanner";

it("warns with the server's notice", () => {
  render(<RunnerBanner notice="No container runtime reachable at /var/run/docker.sock" />);
  expect(screen.getByRole("status")).toHaveTextContent("No container runtime reachable at /var/run/docker.sock");
});
it("renders nothing without a notice", () => {
  const { container } = render(<RunnerBanner />);
  expect(container).toBeEmptyDOMElement();
});
