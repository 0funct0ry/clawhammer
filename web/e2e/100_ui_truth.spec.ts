import { execFileSync } from "node:child_process";
import { mkdtempSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { expect, test } from "@playwright/test";

// M10.1 UI-TRUTH. Runs last (file-name order: numeric prefix) with "boss" signed up. A public Repository gets one Issue
// and one Pull Request; every screen must then show that data, never mock data.
test.describe.configure({ mode: "serial" });

test("Repository header, settings, Home and /pulls show real data only", async ({ page, request, baseURL }) => {
  await page.goto("/sign-in");
  await page.getByLabel("Username or email").fill("boss");
  await page.getByLabel("Password").fill("correct horse battery");
  await page.getByRole("button", { name: "Sign in" }).click();
  await expect(page).toHaveURL(/\/$/);

  await page.goto("/settings/tokens");
  await page.getByRole("button", { name: "New token" }).click();
  await page.getByLabel("Name").fill("ui-truth");
  await page.getByRole("button", { name: "Create token" }).click();
  const token = await page.getByRole("textbox", { name: "Token" }).inputValue();
  await page.getByRole("button", { name: "Done" }).click();

  const auth = { Authorization: `Bearer ${token}` };
  expect((await request.post("/api/v1/repos", { headers: auth, data: { name: "truth", description: "Demo repo", visibility: "public" } })).status()).toBe(201);
  expect((await request.post("/api/v1/repos/boss/truth/issues", { headers: auth, data: { title: "Retry is flaky" } })).status()).toBe(201);

  const dir = mkdtempSync(join(tmpdir(), "cwh-e2e-truth-"));
  const git = (...a: string[]) => execFileSync("git", ["-c", "user.name=Ann", "-c", "user.email=ann@example.com", "-c", "commit.gpgsign=false", ...a], { cwd: dir, env: { ...process.env, GIT_TERMINAL_PROMPT: "0" } });
  const remote = `http://boss:${token}@${new URL(baseURL ?? "http://127.0.0.1:7420").host}/boss/truth.git`;
  git("init", "-q", "-b", "main");
  writeFileSync(join(dir, "README.md"), "# Truth\n");
  git("add", "-A");
  git("commit", "-qm", "init");
  git("push", "-q", remote, "main");
  git("checkout", "-q", "-b", "feature");
  writeFileSync(join(dir, "main.go"), "package main\n\nfunc main() {}\n");
  git("add", "-A");
  git("commit", "-qm", "Add main");
  git("push", "-q", remote, "feature");
  await page.goto("/boss/truth/compare/main...feature");
  await expect(page.getByText("Able to merge")).toBeVisible();
  await page.getByLabel("Pull Request title").fill("Add main");
  await page.getByRole("button", { name: "Create Pull Request" }).click();
  await expect(page.getByRole("heading", { name: /Add main/ })).toBeVisible();

  // Header: real visibility and counts (1 Issue, 1 Pull Request), no Releases count.
  await page.goto("/boss/truth/issues");
  await expect(page.getByRole("tab", { name: /^Issues\s*1$/ })).toBeVisible();
  await expect(page.getByRole("tab", { name: /^Pull Requests\s*1$/ })).toBeVisible();
  await expect(page.getByRole("tab", { name: /^Releases$/ })).toBeVisible();
  await expect(page.getByRole("heading", { level: 1 })).toContainText("public"); // visibility badge in the Repository header

  // Settings show the real description.
  await page.goto("/boss/truth/settings");
  await expect(page.getByLabel("Description")).toHaveValue("Demo repo");

  // Home lists the PR; /pulls is the real cross-Repository list.
  await page.goto("/");
  await expect(page.getByText("Add main")).toBeVisible();
  await page.goto("/pulls");
  await expect(page.getByText("Add main")).toBeVisible();
  await expect(page.getByText("1 open")).toBeVisible();

  // Diff gutter: line numbers never run into the code.
  await page.goto("/boss/truth/pulls/2/files");
  await expect(page.getByText("package main").first()).toBeVisible();
  await expect(page.locator("body")).not.toContainText(/\d+package main/);

  // No mock identities anywhere in the shell.
  await expect(page.locator("body")).not.toContainText(/orbit-web|embedded Runner|Core HTTP API/);
});
