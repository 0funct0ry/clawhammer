import { render, screen } from "@testing-library/react";
import { StateBadge, type IssueState } from "./StateBadge";

it.each<[IssueState, string]>([["Open", "success"], ["Closed", "destructive"], ["Merged", "agent"], ["Draft", "secondary"]])("%s uses %s", (s, v) => {
  render(<StateBadge state={s} />);
  expect(screen.getByText(s)).toHaveAttribute("data-variant", v);
});
