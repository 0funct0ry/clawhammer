import { render, screen } from "@testing-library/react";
import { RepoStateBanner } from "./RepoStateBanner";

it("says a Repository is being imported and links to the migration", () => {
  render(<RepoStateBanner repo={{ is_mirror: false, migration_state: "running" }} migrationId="m1" />);
  expect(screen.getByRole("status")).toHaveTextContent("being imported");
  expect(screen.getByRole("link", { name: "View migration" })).toHaveAttribute("href", "/migrations/m1");
});

it("marks a pull Mirror read-only and shows nothing for an ordinary Repository", () => {
  const { rerender, container } = render(<RepoStateBanner repo={{ is_mirror: true }} />);
  expect(screen.getByRole("status")).toHaveTextContent("read-only");
  rerender(<RepoStateBanner repo={{ is_mirror: false, migration_state: "none" }} />);
  expect(container).toBeEmptyDOMElement();
});
