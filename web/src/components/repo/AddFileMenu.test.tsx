import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, it } from "vitest";
import { Router } from "../../router/Router";
import { AddFileMenu } from "./AddFileMenu";

it("opens New file and Upload files for the current directory", async () => {
  render(<Router><AddFileMenu base="/a/b" refName="main" dir="src/x" /></Router>);
  await userEvent.click(screen.getByRole("button", { name: "Add file" }));
  await userEvent.click(screen.getByRole("menuitem", { name: /New file/ }));
  expect(window.location.pathname).toBe("/a/b/new/main/src/x");
  await userEvent.click(screen.getByRole("button", { name: "Add file" }));
  await userEvent.click(screen.getByRole("menuitem", { name: /Upload files/ }));
  expect(window.location.pathname).toBe("/a/b/upload/main/src/x");
});
