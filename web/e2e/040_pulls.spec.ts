import { execFileSync } from "node:child_process";
import { mkdtempSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { expect, test } from "@playwright/test";

// Runs after 020_issues.spec.ts / 050_repos_browse.spec.ts (file-name order: numeric prefix): "boss" is signed up. A Repository is
// created and two branches are pushed with a git client (a test-time tool only); the flow is then
// branch → compare → Pull Request → squash merge, with a `Fixes #1` Issue closing on merge.
test.describe.configure({ mode: "serial" });

test("branch, compare, open a Pull Request and squash-merge it", async ({ page, request, baseURL }) => {
  await page.goto("/sign-in");
  await page.getByLabel("Username or email").fill("boss");
  await page.getByLabel("Password").fill("correct horse battery");
  await page.getByRole("button", { name: "Sign in" }).click();
  await expect(page).toHaveURL(/\/$/);

  await page.goto("/settings/tokens");
  await page.getByRole("button", { name: "New token" }).click();
  await page.getByLabel("Name").fill("pulls");
  await page.getByRole("button", { name: "Create token" }).click();
  const token = await page.getByRole("textbox", { name: "Token" }).inputValue();
  await page.getByRole("button", { name: "Done" }).click();

  const auth = { Authorization: `Bearer ${token}` };
  expect((await request.post("/api/v1/repos", { headers: auth, data: { name: "pulls-demo" } })).status()).toBe(201);
  expect((await request.post("/api/v1/repos/boss/pulls-demo/issues", { headers: auth, data: { title: "Retry is flaky" } })).status()).toBe(201);

  const dir = mkdtempSync(join(tmpdir(), "cwh-e2e-pulls-"));
  const git = (...a: string[]) => execFileSync("git", ["-c", "user.name=Ann", "-c", "user.email=ann@example.com", "-c", "commit.gpgsign=false", ...a], { cwd: dir, env: { ...process.env, GIT_TERMINAL_PROMPT: "0" } });
  const remote = `http://boss:${token}@${new URL(baseURL ?? "http://127.0.0.1:7420").host}/boss/pulls-demo.git`;
  git("init", "-q", "-b", "main");
  writeFileSync(join(dir, "README.md"), "# Pulls demo\n");
  git("add", "-A");
  git("commit", "-qm", "init");
  git("push", "-q", remote, "main");
  git("checkout", "-q", "-b", "feature");
  writeFileSync(join(dir, "retry.go"), "package main\n\nfunc retry() {}\n");
  git("add", "-A");
  git("commit", "-qm", "Add retry\n\nFixes #1");
  git("push", "-q", remote, "feature");

  await page.goto("/boss/pulls-demo/compare/main...feature");
  await expect(page.getByText("Add retry")).toBeVisible();
  await page.getByRole("button", { name: "Open Pull Request" }).click();
  await page.getByLabel("Pull Request title").fill("Add retry helper");
  await page.getByRole("button", { name: "Create Pull Request" }).click();
  await expect(page.getByRole("heading", { name: /Add retry helper/ })).toBeVisible();
  await expect(page).toHaveURL(/\/pulls\/2$/);

  // The merge engine answers in the background.
  await expect(page.getByText("No conflicts with the base branch")).toBeVisible();
  await page.getByRole("link", { name: /^Files/ }).click();
  await expect(page.getByRole("navigation", { name: "Changed files" })).toBeVisible();
  await expect(page.getByText("func retry()")).toBeVisible();
  await page.getByRole("link", { name: /^Conversation/ }).click();

  await page.getByRole("button", { name: "Merge strategy" }).click();
  await page.getByRole("menuitem", { name: /Squash and merge/ }).click();
  await page.getByRole("button", { name: "Squash and merge" }).click();
  await expect(page.getByText(/Merged into/)).toBeVisible();

  // Fixes #1 closed the Issue.
  await page.goto("/boss/pulls-demo/issues/1");
  await expect(page.getByText(/Closed/).first()).toBeVisible();
});
