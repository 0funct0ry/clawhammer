import { render, screen } from "@testing-library/react";
import { StateBadge, type IssueState } from "./StateBadge";

it.each<[IssueState, string]>([["Open", "open"], ["Closed", "closed"], ["Merged", "merged"], ["Draft", "draft"]])("%s uses the %s pill", (s, v) => {
  render(<StateBadge state={s} />);
  expect(screen.getByText(s)).toHaveClass("state", v);
});
