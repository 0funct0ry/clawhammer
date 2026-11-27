import { render, screen } from "@testing-library/react";
import { SettingsLayout } from "./SettingsLayout";

const groups = [{ heading: "Main", items: [{ id: "a", label: "Alpha" }, { id: "b", label: "Beta", agentOnly: true }] }, { heading: "Empty", items: [{ id: "c", label: "Gamma", agentOnly: true }] }];

it("marks the active item and hides agent-only items when agents are off", () => {
  render(<SettingsLayout groups={groups} base="/x" active="a" title="Alpha" description="d" action={<button>Go</button>}><p>body</p></SettingsLayout>);
  expect(screen.getByRole("link", { name: "Alpha" })).toHaveAttribute("aria-current", "page");
  expect(screen.queryByText("Beta")).toBeNull();
  expect(screen.queryByText("Empty")).toBeNull();
  expect(screen.getByRole("heading", { name: "Alpha" })).toBeInTheDocument();
  expect(screen.getByText("body")).toBeInTheDocument();
});

it("shows agent-only items when agents are on", () => {
  render(<SettingsLayout groups={groups} base="/x" active="b" agents title="Beta"><p /></SettingsLayout>);
  expect(screen.getByRole("link", { name: "Beta" })).toHaveAttribute("href", "/x/b");
});
