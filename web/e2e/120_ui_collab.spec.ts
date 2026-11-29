import { execFileSync } from "node:child_process";
import { mkdtempSync, mkdirSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { expect, test } from "@playwright/test";

// M10.5 UI-COLLAB. Runs last (file-name order: numeric prefix) with "boss" signed up. A Repository gets an Issue template and a
// feature branch (pushed with a git client, a test-time tool only); then, in the UI: an Issue is opened from the
// Bug template, labelled and assigned from the sidebar and locked; two Issues are labelled in bulk; a Pull Request
// is reviewed with a suggestion, the suggestion is committed and the Pull Request is squash-merged.
test.describe.configure({ mode: "serial" });

test("collaboration: template issue, lock, bulk label, review with a suggestion and merge", async ({ page, request, baseURL }) => {
  page.setDefaultTimeout(15000);
  await page.goto("/sign-in");
  await page.getByLabel("Username or email").fill("boss");
  await page.getByLabel("Password").fill("correct horse battery");
  await page.getByRole("button", { name: "Sign in" }).click();
  await expect(page).toHaveURL(/\/$/);

  await page.goto("/settings/tokens");
  await page.getByRole("button", { name: "New token" }).click();
  await page.getByLabel("Name").fill("collab");
  await page.getByRole("button", { name: "Create token" }).click();
  const token = await page.getByRole("textbox", { name: "Token" }).inputValue();
  await page.getByRole("button", { name: "Done" }).click();
  const auth = { Authorization: `Bearer ${token}` };
  expect((await request.post("/api/v1/repos", { headers: auth, data: { name: "collab-demo" } })).status()).toBe(201);

  const dir = mkdtempSync(join(tmpdir(), "cwh-e2e-collab-"));
  const git = (...a: string[]) => execFileSync("git", ["-c", "user.name=Ann", "-c", "user.email=ann@example.com", "-c", "commit.gpgsign=false", ...a], { cwd: dir, env: { ...process.env, GIT_TERMINAL_PROMPT: "0" } });
  const remote = `http://boss:${token}@${new URL(baseURL ?? "http://127.0.0.1:7420").host}/boss/collab-demo.git`;
  git("init", "-q", "-b", "main");
  mkdirSync(join(dir, ".clawhammer", "ISSUE_TEMPLATE"), { recursive: true });
  writeFileSync(join(dir, ".clawhammer", "ISSUE_TEMPLATE", "bug.md"), "---\nname: Bug report\nabout: Something is broken\nlabels: [bug]\n---\n## Steps to reproduce\n");
  writeFileSync(join(dir, "README.md"), "# Collab demo\n");
  git("add", "-A");
  git("commit", "-qm", "init");
  git("push", "-q", remote, "main");
  git("checkout", "-q", "-b", "feature");
  writeFileSync(join(dir, "calc.go"), "package main\n\nfunc add(a, b int) int {\n\treturn a - b\n}\n");
  git("add", "-A");
  git("commit", "-qm", "Add calc");
  git("push", "-q", remote, "feature");

  // Issue from the Bug template, assigned from the sidebar, then locked.
  await page.goto("/boss/collab-demo/issues/new");
  await page.getByRole("radio", { name: "Bug report" }).click();
  await expect(page.getByLabel("Issue body")).toHaveValue(/Steps to reproduce/);
  await page.getByLabel("Title", { exact: true }).fill("Crash on start");
  await page.getByRole("button", { name: "Edit assignees" }).click();
  await page.getByRole("option", { name: /boss/ }).click();
  await page.keyboard.press("Escape");
  await page.getByRole("button", { name: "Create Issue" }).click();
  await expect(page.getByRole("heading", { name: /Crash on start/ })).toBeVisible();
  await expect(page.locator("aside.side").getByText("bug")).toBeVisible();
  await page.getByRole("button", { name: "Lock conversation" }).click();
  await page.getByRole("menuitem", { name: "Resolved" }).click();
  await expect(page.getByText("This conversation is locked")).toBeVisible();

  // Bulk: label two Issues.
  expect((await request.post("/api/v1/repos/boss/collab-demo/issues", { headers: auth, data: { title: "Second" } })).status()).toBe(201);
  await page.goto("/boss/collab-demo/issues");
  await page.getByRole("checkbox", { name: "Select all" }).check();
  await expect(page.getByText("2 selected")).toBeVisible();
  await page.getByRole("button", { name: "Add label to selected" }).click();
  await page.getByRole("menuitem", { name: "enhancement" }).click();
  await expect(page.getByText("Updated 2 items")).toBeVisible();
  await page.getByLabel("Filter Issues").fill("is:open label:enhancement");
  await expect(page.getByText("Second")).toBeVisible();
  await expect(page.getByText("Crash on start")).toBeVisible();

  // Review a Pull Request with a suggestion, commit it and squash-merge.
  expect((await request.post("/api/v1/repos/boss/collab-demo/pulls", { headers: auth, data: { head: "feature", title: "Add calc" } })).status()).toBe(201);
  await page.goto("/boss/collab-demo/pulls/3/files");
  // Dispatch the click: on a short diff the sticky toolbar and file header can cover the line when the page is scrolled to its end.
  await page.getByLabel("Comment on line 4").dispatchEvent("click");
  await page.getByRole("button", { name: "± Add suggestion" }).click();
  await page.getByLabel(/^Comment on calc.go:4$/).fill("```suggestion\n\treturn a + b\n```");
  await page.getByRole("button", { name: "Add review comment" }).click();
  await page.getByRole("button", { name: /Review changes/ }).click();
  await page.getByRole("dialog", { name: "Review changes" }).getByRole("button", { name: "Comment", exact: true }).click();
  await expect(page.getByText("Review submitted")).toBeVisible();
  await page.getByRole("button", { name: "Commit suggestion" }).click();
  await expect(page.getByText("Suggestion committed")).toBeVisible();

  await page.goto("/boss/collab-demo/pulls/3");
  await expect(page.getByText("No conflicts with the base branch")).toBeVisible();
  await page.getByRole("button", { name: "Merge strategy" }).click();
  await page.getByRole("menuitem", { name: /Squash and merge/ }).click();
  await page.getByRole("button", { name: "Squash and merge" }).click();
  await expect(page.getByText(/Merged into/)).toBeVisible();
});
