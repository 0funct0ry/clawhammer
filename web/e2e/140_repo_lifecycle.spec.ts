import { expect, test } from "@playwright/test";

// Runs last (file-name order: numeric prefix): "boss" exists. Demo of M11: fork a Repository into the personal account, edit its README in the
// browser on a new branch, open a Pull Request to the parent from the fork, merge it; then archive the parent and confirm writes fail.
test.describe.configure({ mode: "serial" });

test("fork, edit in the browser, open a cross-repository Pull Request, merge, then archive", async ({ page, request }) => {
  await page.goto("/sign-in");
  await page.getByLabel("Username or email").fill("boss");
  await page.getByLabel("Password").fill("correct horse battery");
  await page.getByRole("button", { name: "Sign in" }).click();
  await expect(page).toHaveURL(/\/$/);

  await page.goto("/settings/tokens");
  await page.getByRole("button", { name: "New token" }).click();
  await page.getByLabel("Name").fill("lifecycle");
  await page.getByRole("button", { name: "Create token" }).click();
  const token = await page.getByRole("textbox", { name: "Token" }).inputValue();
  await page.getByRole("button", { name: "Done" }).click();
  const auth = { Authorization: `Bearer ${token}` };
  expect((await request.post("/api/v1/repos", { headers: auth, data: { name: "lifecycle-api", readme: true, visibility: "public" } })).status()).toBe(201);

  // Fork into the personal account under another name.
  await page.goto("/boss/lifecycle-api/fork");
  await page.getByLabel("Name").fill("lifecycle-fork");
  await page.getByRole("button", { name: "Create fork" }).click();
  await expect(page).toHaveURL(/\/boss\/lifecycle-fork$/);
  await expect(page.getByText(/forked from/)).toBeVisible();

  // Edit the README in the browser and commit to a new branch.
  await page.goto("/boss/lifecycle-fork/edit/main/README.md");
  // Type into CodeMirror itself, not the textarea shown while its chunk loads (that one is replaced mid-typing on a slow runner).
  const editor = page.locator(".cm-content[aria-label='File contents']");
  await expect(editor).toContainText("# lifecycle-api");
  await editor.click();
  await expect(editor).toBeFocused();
  await editor.pressSequentially("\nEdited in the browser.\n");
  await page.getByRole("button", { name: "Commit changes…" }).click();
  await page.getByLabel(/Create a new branch/).check();
  await page.getByRole("button", { name: "Commit changes" }).last().click();
  await expect(page).toHaveURL(/\/compare\//);

  // Open the Pull Request from the fork to the parent (API: the Compare page offers the same through its fork panel).
  const pr = await request.post("/api/v1/repos/boss/lifecycle-api/pulls", { headers: auth, data: { title: "README edit", head: "boss-patch-1", head_repo: "boss/lifecycle-fork", base: "main" } });
  expect(pr.status()).toBe(201);
  await page.goto("/boss/lifecycle-api/pulls/1");
  await expect(page.getByRole("heading", { name: /README edit/ })).toBeVisible();
  await expect(page.getByText("No conflicts with the base branch")).toBeVisible();
  await page.getByRole("button", { name: "Merge strategy" }).click();
  await page.getByRole("menuitem", { name: /Squash and merge/ }).click();
  await page.getByRole("button", { name: "Squash and merge" }).click();
  await expect(page.getByText(/Merged into/)).toBeVisible();

  // Archive the parent: the banner shows and writes are refused.
  await page.goto("/boss/lifecycle-api/settings/repository");
  await page.getByRole("button", { name: "Archive" }).click();
  await page.getByRole("textbox", { name: /Type/ }).fill("boss/lifecycle-api");
  await page.getByRole("button", { name: "Archive" }).last().click();
  await expect(page.getByText("This Repository is archived")).toBeVisible();
  const refused = await request.put("/api/v1/repos/boss/lifecycle-api/contents/x.txt", { headers: auth, data: { message: "x", content: "eA==", new_branch: "x" } });
  expect(refused.status()).toBe(403);
});
