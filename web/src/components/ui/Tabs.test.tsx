import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { Tabs } from "./Tabs";

const tabs = [{ id: "a", label: "Code" }, { id: "b", label: "Issues", count: 3 }, { id: "c", label: "Pulls" }];
function Wrap() { const [v, s] = useState("a"); return <Tabs label="repo" tabs={tabs} value={v} onChange={s} />; }

it("exposes tab roles and selection", () => {
  render(<Wrap />);
  expect(screen.getByRole("tablist", { name: "repo" })).toBeInTheDocument();
  expect(screen.getByRole("tab", { name: "Code" })).toHaveAttribute("aria-selected", "true");
  expect(screen.getByText("3")).toBeInTheDocument();
});
it("arrow keys, Home and End move selection", async () => {
  render(<Wrap />);
  screen.getByRole("tab", { name: "Code" }).focus();
  await userEvent.keyboard("{ArrowRight}");
  expect(screen.getByRole("tab", { name: /Issues/ })).toHaveAttribute("aria-selected", "true");
  await userEvent.keyboard("{End}");
  expect(screen.getByRole("tab", { name: "Pulls" })).toHaveAttribute("aria-selected", "true");
  await userEvent.keyboard("{ArrowRight}");
  expect(screen.getByRole("tab", { name: "Code" })).toHaveAttribute("aria-selected", "true");
});
