import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { mockFetch } from "../../test-utils/mockFetch";
import { ReadmeCard } from "./ReadmeCard";

const readme = { path: "README.md", html: "<p>Hello readme</p>" };

it("shows the README, and loads the LICENSE tab lazily", async () => {
  const calls = mockFetch({ "GET /api/v1/repos/a/b/blob/main/LICENSE": { body: { kind: "text", lines: ["MIT License", "Copyright"], line_count: 2 } } });
  render(<ReadmeCard owner="a" repo="b" refName="main" readme={readme} files={["README.md", "LICENSE"]} />);
  expect(screen.getByText("Hello readme")).toBeInTheDocument();
  expect(calls).toHaveLength(0);
  await userEvent.click(screen.getByRole("tab", { name: "LICENSE" }));
  expect(await screen.findByText(/MIT License/)).toBeInTheDocument();
});

it("offers AGENTS.md only when the file exists and renders it as Markdown", async () => {
  mockFetch({ "GET /api/v1/repos/a/b/blob/main/AGENTS.md": { body: { kind: "text", markdown: "<h1>Agent rules</h1>", line_count: 1 } } });
  const { rerender } = render(<ReadmeCard owner="a" repo="b" refName="main" readme={readme} files={["README.md"]} />);
  expect(screen.queryByRole("tab", { name: "AGENTS.md" })).toBeNull();
  rerender(<ReadmeCard owner="a" repo="b" refName="main" readme={readme} files={["README.md", "AGENTS.md"]} />);
  await userEvent.click(screen.getByRole("tab", { name: "AGENTS.md" }));
  expect(await screen.findByText("Agent rules")).toBeInTheDocument();
});
