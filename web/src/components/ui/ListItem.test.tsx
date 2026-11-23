import { render, screen } from "@testing-library/react";
import { ListItem } from "./ListItem";

it("renders title, meta and slots", () => {
  render(<ul><ListItem leading={<i>L</i>} title="Fix bug" meta="opened today" trailing={<b>T</b>} /></ul>);
  expect(screen.getByRole("listitem")).toBeInTheDocument();
  ["Fix bug", "opened today", "L", "T"].forEach((t) => expect(screen.getByText(t)).toBeInTheDocument());
});
