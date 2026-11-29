import { expect, test } from "@playwright/test";

// "boss" owns the empty Repository boss/atlas-api (created here through the API when 060_repos.spec.ts has not run yet).
test.describe.configure({ mode: "serial" });

test("create, label, assign, search and close an Issue", async ({ page, request }) => {
  await page.goto("/sign-in");
  await page.getByLabel("Username or email").fill("boss");
  await page.getByLabel("Password").fill("correct horse battery");
  await page.getByRole("button", { name: "Sign in" }).click();
  await expect(page).toHaveURL(/\/$/);

  await page.goto("/settings/tokens");
  await page.getByRole("button", { name: "New token" }).click();
  await page.getByLabel("Name").fill("issues");
  await page.getByRole("button", { name: "Create token" }).click();
  const token = await page.getByRole("textbox", { name: "Token" }).inputValue();
  await page.getByRole("button", { name: "Done" }).click();
  const made = await request.post("/api/v1/repos", { headers: { Authorization: `Bearer ${token}` }, data: { name: "atlas-api" } });
  expect([201, 409]).toContain(made.status());

  await page.goto("/boss/atlas-api/issues");
  await expect(page.getByText(/No open Issues yet/)).toBeVisible();

  for (const [title, label] of [["Retry logic is flaky", "bug"], ["Docs typo in README", "documentation"], ["Add a CLI flag", "enhancement"]]) {
    await page.getByRole("button", { name: /New Issue/ }).click();
    await expect(page).toHaveURL(/\/issues\/new$/);
    await page.getByLabel("Title", { exact: true }).fill(title);
    await page.getByLabel("Issue body").fill(`Please look at: ${title}. See #1`);
    await page.getByRole("button", { name: "Edit labels" }).click();
    await page.getByRole("option", { name: new RegExp(`${label}$`) }).click();
    await page.keyboard.press("Escape");
    await page.getByRole("button", { name: "Create Issue" }).click();
    await expect(page.getByRole("heading", { name: new RegExp(title) })).toBeVisible();
    await page.goto("/boss/atlas-api/issues");
  }

  // Assign the first Issue to yourself from the sidebar.
  await page.getByText("Retry logic is flaky").click();
  await page.getByRole("button", { name: "Edit assignees" }).click();
  await page.getByRole("option", { name: /boss/ }).click();
  await page.keyboard.press("Escape");
  await expect(page.locator("aside.side").getByText("boss")).toBeVisible();
  await page.getByLabel("Comment").fill("Looking at it");
  await page.getByRole("button", { name: "Comment", exact: true }).click();
  await expect(page.getByText("Looking at it")).toBeVisible();

  // Search with the query syntax.
  await page.goto("/boss/atlas-api/issues");
  await page.getByLabel("Filter Issues").fill('is:open label:bug "retry"');
  await expect(page.getByText("Retry logic is flaky")).toBeVisible();
  await expect(page.getByText("Docs typo in README")).toHaveCount(0);

  // Close it; it leaves the open list and shows under closed.
  await page.getByText("Retry logic is flaky").click();
  await page.getByRole("button", { name: "Close Issue" }).click();
  await expect(page.getByText(/Closed/).first()).toBeVisible();
  await page.goto("/boss/atlas-api/issues");
  await expect(page.getByRole("button", { name: "2 Open" })).toBeVisible();
  await expect(page.getByRole("button", { name: "1 Closed" })).toBeVisible();
});
