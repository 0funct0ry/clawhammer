import { render, screen } from "@testing-library/react";
import { AgentCapabilities } from "./AgentCapabilities";

it("lists what the scopes allow and hides writes when read-only", () => {
  const { rerender } = render(<AgentCapabilities scopes={["mcp", "repo:read", "repo:write"]} toolsets={[]} readOnly={false} />);
  expect(screen.getByText(/Open, review and merge Pull Requests/)).toBeInTheDocument();
  rerender(<AgentCapabilities scopes={["mcp", "repo:read", "repo:write"]} toolsets={[]} readOnly />);
  expect(screen.queryByText(/merge Pull Requests/)).toBeNull();
  rerender(<AgentCapabilities scopes={["mcp"]} toolsets={[]} readOnly />);
  expect(screen.getByText(/add the repo:read scope/)).toBeInTheDocument();
});
