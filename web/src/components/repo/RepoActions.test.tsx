import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, it } from "vitest";
import { Router } from "../../router/Router";
import { mockFetch } from "../../test-utils/mockFetch";
import { signInAs } from "../../test-utils/session";
import { RepoActions } from "./RepoActions";

const social = { topics: [], website: "", stars: 1, watchers: 1, forks: 2, starred: false, watching: "" as const };

it("Fork opens the fork page; templates also offer Use this template", async () => {
  signInAs();
  mockFetch({});
  render(<Router><RepoActions owner="a" repo="b" social={social} template /></Router>);
  await userEvent.click(screen.getByRole("button", { name: "Use this template" }));
  expect(window.location.pathname + window.location.search).toBe("/new/repo?template=a/b");
  await userEvent.click(screen.getByRole("button", { name: /Fork/ }));
  expect(window.location.pathname).toBe("/a/b/fork");
});

it("has no template button for ordinary Repositories", () => {
  signInAs();
  render(<Router><RepoActions owner="a" repo="b" social={social} /></Router>);
  expect(screen.queryByRole("button", { name: "Use this template" })).toBeNull();
});
