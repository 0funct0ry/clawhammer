import { render, screen } from "@testing-library/react";
import { RunStatusIcon } from "./RunStatusIcon";

it.each([["queued", "", "queued"], ["blocked", "", "blocked"], ["running", "", "running"], ["completed", "success", "success"], ["completed", "failure", "failure"],
  ["completed", "cancelled", "cancelled"], ["completed", "skipped", "skipped"], ["completed", "timed_out", "timed out"]])("%s/%s is named %s", (status, conclusion, name) => {
  render(<RunStatusIcon status={status} conclusion={conclusion} />);
  expect(screen.getByRole("img", { name })).toBeInTheDocument();
});
