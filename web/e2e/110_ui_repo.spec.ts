import { execFileSync } from "node:child_process";
import { mkdtempSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { expect, test } from "@playwright/test";

// M10.4 UI-REPO. Runs after the other specs with "boss" signed up: star and watch, blame, Compare → new Pull
// Request, a protected-branch delete refusal, and branch delete + restore.
test.describe.configure({ mode: "serial" });

test("browse, star, watch, compare to a Pull Request, protected delete refused, delete and restore", async ({ page, request, baseURL }) => {
  await page.goto("/sign-in");
  await page.getByLabel("Username or email").fill("boss");
  await page.getByLabel("Password").fill("correct horse battery");
  await page.getByRole("button", { name: "Sign in" }).click();
  await expect(page).toHaveURL(/\/$/);

  await page.goto("/settings/tokens");
  await page.getByRole("button", { name: "New token" }).click();
  await page.getByLabel("Name").fill("ui-repo");
  await page.getByRole("checkbox", { name: "repo:admin" }).check(); // protection rules need repo:admin
  await page.getByRole("button", { name: "Create token" }).click();
  const token = await page.getByRole("textbox", { name: "Token" }).inputValue();
  await page.getByRole("button", { name: "Done" }).click();
  const auth = { Authorization: `Bearer ${token}` };

  expect((await request.post("/api/v1/repos", { headers: auth, data: { name: "uirepo", description: "Demo", visibility: "public" } })).status()).toBe(201);
  expect((await request.post("/api/v1/repos/boss/uirepo/labels", { headers: auth, data: { name: "bug", color: "d73a4a" } })).status()).toBeLessThan(500);

  const dir = mkdtempSync(join(tmpdir(), "cwh-e2e-uirepo-"));
  const git = (...a: string[]) => execFileSync("git", ["-c", "user.name=Ann", "-c", "user.email=ann@example.com", "-c", "commit.gpgsign=false", ...a], { cwd: dir, env: { ...process.env, GIT_TERMINAL_PROMPT: "0" } });
  const remote = `http://boss:${token}@${new URL(baseURL ?? "http://127.0.0.1:7420").host}/boss/uirepo.git`;
  git("init", "-q", "-b", "main");
  writeFileSync(join(dir, "main.go"), "package main\n\nfunc main() {}\n");
  git("add", "-A");
  git("commit", "-qm", "init");
  git("push", "-q", remote, "main");
  git("checkout", "-q", "-b", "feature");
  writeFileSync(join(dir, "extra.go"), "package main\n");
  git("add", "-A");
  git("commit", "-qm", "Add extra");
  git("push", "-q", remote, "feature");

  // Code view: summary bar, languages, header counts; star and watch.
  await page.goto("/boss/uirepo");
  await expect(page.getByRole("group", { name: "Repository summary" })).toContainText("commit");
  await expect(page.getByRole("img", { name: /^Languages: Go/ })).toBeVisible();
  await page.getByRole("button", { name: "Star", exact: true }).click();
  await expect(page.getByRole("button", { name: "Unstar" })).toBeVisible();
  await page.getByRole("button", { name: "Watch", exact: true }).click();
  await page.getByRole("menuitemcheckbox", { name: /All activity/ }).click();
  await page.reload();
  await expect(page.getByRole("button", { name: "Unstar" })).toBeVisible();

  // Blame via the Code | Blame switch.
  await page.goto("/boss/uirepo/blob/main/main.go");
  await page.getByRole("radio", { name: "Blame" }).click();
  await expect(page).toHaveURL(/\/blame\/main\/main\.go$/);
  await expect(page.getByRole("radio", { name: "Blame" })).toBeChecked();

  // Compare → new Pull Request with a label.
  await page.goto("/boss/uirepo/compare/main...feature");
  await expect(page.getByText("Able to merge")).toBeVisible();
  await page.getByLabel("Pull Request title").fill("Add extra");
  await page.getByRole("button", { name: /Edit labels/ }).click();
  await page.getByRole("menuitem", { name: /bug/ }).click();
  await page.getByRole("button", { name: "Create Pull Request" }).click();
  await expect(page.getByRole("heading", { name: /Add extra/ })).toBeVisible();

  // A protected branch refuses deletion.
  expect((await request.post("/api/v1/repos/boss/uirepo/protection", { headers: auth, data: { pattern: "release/*", rules: { block_deletion: true } } })).status()).toBe(201);
  expect((await request.post("/api/v1/repos/boss/uirepo/branches", { headers: auth, data: { name: "release/1" } })).status()).toBe(201);
  await page.goto("/boss/uirepo/branches");
  await page.getByRole("button", { name: "Actions for release/1" }).click();
  await page.getByRole("menuitem", { name: /Delete/ }).click();
  await page.getByRole("button", { name: "Delete branch" }).click();
  await expect(page.getByRole("alert")).toContainText("protected");
  await page.getByRole("button", { name: "Cancel" }).click();

  // Delete an unprotected branch, then restore it.
  expect((await request.post("/api/v1/repos/boss/uirepo/branches", { headers: auth, data: { name: "scratch" } })).status()).toBe(201);
  await page.goto("/boss/uirepo/branches");
  await page.getByRole("button", { name: "Actions for scratch" }).click();
  await page.getByRole("menuitem", { name: /Delete/ }).click();
  await page.getByRole("button", { name: "Delete branch" }).click();
  await expect(page.getByRole("button", { name: "Restore" })).toBeVisible();
  await page.getByRole("button", { name: "Restore" }).click();
  await expect(page.getByRole("button", { name: "Actions for scratch" })).toBeVisible();

  // Activity.
  await page.goto("/boss/uirepo/activity");
  await expect(page.getByText(/commit/).first()).toBeVisible();
});
