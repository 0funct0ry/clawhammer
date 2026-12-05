import { execFileSync } from "node:child_process";
import { mkdtempSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { expect, test } from "@playwright/test";

// Runs after 040_pulls.spec.ts (file-name order: numeric prefix): "boss" exists. A Repository with a CODEOWNERS file and a feature
// branch is pushed with a git client (a test-time tool only); then, in the UI: two inline suggestions are
// buffered into a review, the review is submitted, both suggestions are queued and committed as one commit.
// (Approving needs a second User, which the API tests cover; the author cannot approve their own Pull Request.)
test.describe.configure({ mode: "serial" });

test("review a Pull Request with two inline suggestions and batch-apply them", async ({ page, request, baseURL }) => {
  await page.goto("/sign-in");
  await page.getByLabel("Username or email").fill("boss");
  await page.getByLabel("Password").fill("correct horse battery");
  await page.getByRole("button", { name: "Sign in" }).click();
  await expect(page).toHaveURL(/\/$/);

  await page.goto("/settings/tokens");
  await page.getByRole("button", { name: "New token" }).click();
  await page.getByLabel("Name").fill("reviews");
  await page.getByRole("button", { name: "Create token" }).click();
  const token = await page.getByRole("textbox", { name: "Token" }).inputValue();
  await page.getByRole("button", { name: "Done" }).click();
  const auth = { Authorization: `Bearer ${token}` };
  expect((await request.post("/api/v1/repos", { headers: auth, data: { name: "reviews-demo" } })).status()).toBe(201);

  const dir = mkdtempSync(join(tmpdir(), "cwh-e2e-reviews-"));
  const git = (...a: string[]) => execFileSync("git", ["-c", "user.name=Ann", "-c", "user.email=ann@example.com", "-c", "commit.gpgsign=false", ...a], { cwd: dir, env: { ...process.env, GIT_TERMINAL_PROMPT: "0" } });
  const remote = `http://boss:${token}@${new URL(baseURL ?? "http://127.0.0.1:7420").host}/boss/reviews-demo.git`;
  git("init", "-q", "-b", "main");
  writeFileSync(join(dir, "CODEOWNERS"), "*.go @boss\n");
  writeFileSync(join(dir, "README.md"), "# Reviews demo\n");
  git("add", "-A");
  git("commit", "-qm", "init");
  git("push", "-q", remote, "main");
  git("checkout", "-q", "-b", "feature");
  writeFileSync(join(dir, "calc.go"), "package main\n\nfunc add(a, b int) int {\n\treturn a - b\n}\n\nfunc sub(a, b int) int {\n\treturn a + b\n}\n");
  git("add", "-A");
  git("commit", "-qm", "Add calc");
  git("push", "-q", remote, "feature");

  expect((await request.post("/api/v1/repos/boss/reviews-demo/pulls", { headers: auth, data: { head: "feature", title: "Add calc" } })).status()).toBe(201);
  await page.goto("/boss/reviews-demo/pulls/1/files");
  await expect(page.getByText("owner: @boss")).toBeVisible();

  const suggest = async (line: number, replacement: string) => {
    await page.getByLabel(`Comment on line ${line}`).click();
    await page.getByRole("button", { name: "± Add suggestion" }).click();
    const box = page.getByLabel(new RegExp(`^Comment on calc.go:${line}$`));
    await box.fill("```suggestion\n" + replacement + "\n```");
    await page.getByRole("button", { name: "Add review comment" }).click();
    await expect(page.getByText("Added to your review")).toBeVisible();
  };
  await suggest(4, "\treturn a + b");
  await suggest(8, "\treturn a - b");
  const reviewBtn = page.getByRole("button", { name: "Review changes", exact: true });
  await expect(reviewBtn).toContainText("(2)");
  await reviewBtn.click();
  await page.getByRole("dialog", { name: "Review changes" }).getByRole("button", { name: "Comment", exact: true }).click();
  await expect(page.getByText("Review submitted")).toBeVisible();

  const batch = page.getByRole("button", { name: "Add to batch" });
  await batch.first().click();
  await batch.first().click();
  await expect(page.getByText("2 suggestions in batch")).toBeVisible();
  await page.getByRole("button", { name: "Commit suggestions" }).click();
  await expect(page.getByText("Suggestions committed")).toBeVisible();

  await page.goto("/boss/reviews-demo/pulls/1");
  await expect(page.getByText(/applied 2 suggestions/)).toBeVisible();
  await expect(page.getByText("@boss", { exact: true })).toBeVisible();
});
