import { render, screen } from "@testing-library/react";
import { AgentSnippet } from "./AgentSnippet";

const parts = [{ title: "Run once", language: "bash" as const, text: "claude mcp add x" }, { title: "config.toml", language: "toml" as const, text: "[a]\nb = 1" }];

it("renders each part with its own copy button and no warning without a secret", () => {
  render(<AgentSnippet parts={parts} secretShown={false} />);
  expect(screen.getByLabelText("Run once")).toHaveValue("claude mcp add x");
  expect(screen.getByLabelText("config.toml")).toHaveTextContent("b = 1");
  expect(screen.getByRole("button", { name: "Copy config.toml text" })).toBeInTheDocument();
  expect(screen.queryByRole("alert")).toBeNull();
});

it("warns that the token is shown once", () => {
  render(<AgentSnippet parts={parts} secretShown />);
  expect(screen.getByRole("alert")).toHaveTextContent("shown once");
});
