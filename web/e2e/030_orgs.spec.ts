import { expect, test } from "@playwright/test";

// Runs after 010_foundation.spec.ts (file-name order: numeric prefix) where "boss" exists; before 060_repos.spec.ts.
test.describe.configure({ mode: "serial" });

test("create an Organization, a Team and an internal Repository", async ({ page }) => {
  await page.goto("/sign-in");
  await page.getByLabel("Username or email").fill("boss");
  await page.getByLabel("Password").fill("correct horse battery");
  await page.getByRole("button", { name: "Sign in" }).click();
  await expect(page).toHaveURL(/\/$/);

  await page.getByRole("button", { name: "Create" }).click();
  await page.getByRole("menuitem", { name: "New Organization" }).click();
  await page.getByLabel("Organization name").fill("northwind");
  await page.getByLabel("Display name").fill("Northwind Labs");
  await page.getByRole("button", { name: "Create Organization" }).click();
  await expect(page).toHaveURL(/\/northwind$/);
  await expect(page.getByText("Northwind Labs")).toBeVisible();

  await page.getByRole("tab", { name: "Settings" }).click();
  await expect(page).toHaveURL(/\/northwind\/-\/settings\/organization$/);
  await page.getByRole("tab", { name: "Teams" }).click(); // Teams live on their own Organization tab
  await page.getByRole("button", { name: "New Team" }).click();
  await page.getByLabel("Team name").fill("backend");
  await page.getByRole("radio", { name: "write" }).click();
  await page.getByRole("button", { name: "Create Team" }).click();
  await expect(page.getByRole("link", { name: "backend" })).toBeVisible();

  await page.goto("/northwind");
  await page.getByRole("button", { name: /New Repository/ }).first().click();
  await page.getByLabel("Name").fill("ledger");
  await page.getByRole("radio", { name: /^Internal/ }).click();
  await page.getByRole("button", { name: "Create Repository" }).click();
  await expect(page).toHaveURL(/\/northwind\/ledger$/);
});
