import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Router } from "../../router/Router";
import type { Repo, RepoSocial } from "../../lib/repos";
import { AboutCard } from "./AboutCard";

const repo = { id: "1", owner: "a", name: "b", description: "Core API", visibility: "public", default_branch: "main", is_archived: false, empty: false, size_bytes: 1024, pushed_at: null, created_at: "" } as Repo;
const social: RepoSocial = { topics: ["go"], website: "https://x.io", stars: 12, watchers: 4, forks: 1, starred: false, watching: "" };

it("shows description, website, topics, counts and languages", () => {
  render(<Router><AboutCard repo={repo} social={social} languages={[{ name: "Go", bytes: 10 }]} canEdit={false} /></Router>);
  expect(screen.getByText("Core API")).toBeInTheDocument();
  expect(screen.getByRole("link", { name: "x.io" })).toHaveAttribute("href", "https://x.io");
  expect(screen.getByRole("link", { name: "go" })).toHaveAttribute("href", "/explore/repos?topic=go");
  expect(screen.getByText("stars").parentElement).toHaveTextContent("12 stars");
  expect(screen.getByText("Languages")).toBeInTheDocument();
  expect(screen.queryByRole("button", { name: "Edit repository details" })).toBeNull();
});

it("the gear opens the edit dialog for signed-in users", async () => {
  render(<Router><AboutCard repo={repo} social={social} languages={[]} canEdit /></Router>);
  await userEvent.click(screen.getByRole("button", { name: "Edit repository details" }));
  expect(screen.getByRole("dialog", { name: "Edit repository details" })).toBeInTheDocument();
});
