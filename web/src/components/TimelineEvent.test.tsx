import { render, screen } from "@testing-library/react";
import { TimelineEvent } from "./TimelineEvent";

it("describes a label event with its actor", () => {
  render(<TimelineEvent c={{ id: "e", author: { id: "u", slug: "bob", kind: "user" }, body: "", kind: "event", event: '{"type":"assigned","assignee":"scout"}', created_at: new Date().toISOString(), edited_at: null }} />);
  expect(screen.getByText("bob")).toBeInTheDocument();
  expect(screen.getByText(/assigned scout/)).toBeInTheDocument();
});
