import { execFileSync } from "node:child_process";
import { mkdtempSync, mkdirSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { expect, test } from "@playwright/test";

// Runs after 060_repos.spec.ts on the same instance ("boss" exists). Pushes a fixture history with a real
// git client (a test-time tool only), then browses it: tree → file → blame → commit.
test.describe.configure({ mode: "serial" });

test("browse a pushed Repository: tree, file, blame, commit", async ({ page, request, baseURL }) => {
  await page.goto("/sign-in");
  await page.getByLabel("Username or email").fill("boss");
  await page.getByLabel("Password").fill("correct horse battery");
  await page.getByRole("button", { name: "Sign in" }).click();
  await expect(page).toHaveURL(/\/$/);

  await page.goto("/settings/tokens");
  await page.getByRole("button", { name: "New token" }).click();
  await page.getByLabel("Name").fill("browse");
  await page.getByRole("button", { name: "Create token" }).click();
  const token = await page.getByRole("textbox", { name: "Token" }).inputValue();
  await page.getByRole("button", { name: "Done" }).click();

  const created = await request.post("/api/v1/repos", { headers: { Authorization: `Bearer ${token}` }, data: { name: "browse-demo" } });
  expect(created.status()).toBe(201);

  const dir = mkdtempSync(join(tmpdir(), "cwh-e2e-"));
  const git = (...a: string[]) => execFileSync("git", ["-c", "user.name=Ann", "-c", "user.email=ann@example.com", "-c", "commit.gpgsign=false", ...a], { cwd: dir, env: { ...process.env, GIT_TERMINAL_PROMPT: "0" } });
  git("init", "-q", "-b", "main");
  mkdirSync(join(dir, "src"));
  writeFileSync(join(dir, "README.md"), "# Browse demo\n\nSee [main](src/main.go).\n");
  writeFileSync(join(dir, "src", "main.go"), "package main\n\nfunc main() {}\n");
  git("add", "-A");
  git("commit", "-qm", "first commit");
  writeFileSync(join(dir, "src", "main.go"), "package main\n\nfunc main() {}\nfunc helper() {}\n");
  git("commit", "-aqm", "add helper");
  const remote = new URL(baseURL ?? "http://127.0.0.1:7420");
  git("push", "-q", `http://boss:${token}@${remote.host}/boss/browse-demo.git`, "main");

  await page.goto("/boss/browse-demo");
  await expect(page.getByRole("heading", { name: "Browse demo" })).toBeVisible();
  await page.getByRole("link", { name: /^src/ }).click();
  await expect(page).toHaveURL(/\/tree\/main\/src$/);
  await page.getByRole("link", { name: /main\.go/ }).click();
  await expect(page).toHaveURL(/\/blob\/main\/src\/main\.go$/);
  await expect(page.getByText("func")).not.toHaveCount(0);

  await page.getByRole("radio", { name: "Blame" }).click();
  await expect(page).toHaveURL(/\/blame\/main\/src\/main\.go$/);
  await expect(page.locator("tbody tr")).toHaveCount(4);

  await page.getByRole("radio", { name: "Code" }).click();
  await page.goto("/boss/browse-demo/commits/main");
  await expect(page.getByText("add helper")).toBeVisible();
  await page.getByText("add helper").click();
  await expect(page).toHaveURL(/\/commit\/[0-9a-f]{40}$/);
  await expect(page.getByText("+func helper() {}")).toBeVisible();
});
