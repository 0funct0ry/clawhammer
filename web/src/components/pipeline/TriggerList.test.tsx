import { render, screen } from "@testing-library/react";
import { TriggerList } from "./TriggerList";

it("describes each trigger with its filters", () => {
  render(<TriggerList model={{ on: {
    push: { branches: ["main", "release/*"], paths_ignore: ["docs/**"] }, pull_request: { branches: ["main"] },
    schedule: [{ cron: "0 4 * * 1", timezone: "Europe/London", branch: "main" }], manual: { inputs: { race: { type: "bool" } } },
  } }} />);
  expect(screen.getByText("push")).toBeInTheDocument();
  expect(screen.getByText("main, release/*")).toBeInTheDocument();
  expect(screen.getByText("docs/**")).toBeInTheDocument();
  expect(screen.getByText("opened, synchronized, reopened")).toBeInTheDocument();
  expect(screen.getByText("0 4 * * 1")).toBeInTheDocument();
  expect(screen.getByText(/race \(bool\)/)).toBeInTheDocument();
});

it("explains a manual-only Pipeline and an unfiltered push", () => {
  const { rerender } = render(<TriggerList model={{}} />);
  expect(screen.getByText(/only runs when started manually/)).toBeInTheDocument();
  rerender(<TriggerList model={{ on: { push: {} } }} />);
  expect(screen.getByText("every branch and tag")).toBeInTheDocument();
});
