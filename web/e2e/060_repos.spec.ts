import { expect, test } from "@playwright/test";

// Runs after 010_foundation.spec.ts (file-name order: numeric prefix) on the same fresh instance, where "boss" exists.
test.describe.configure({ mode: "serial" });

test("create a Repository and a token, then see the empty-Repository setup", async ({ page }) => {
  await page.goto("/sign-in");
  await page.getByLabel("Username or email").fill("boss");
  await page.getByLabel("Password").fill("correct horse battery");
  await page.getByRole("button", { name: "Sign in" }).click();
  await expect(page).toHaveURL(/\/$/);

  await page.goto("/settings/tokens");
  await page.getByRole("button", { name: "New token" }).click();
  await page.getByLabel("Name").fill("e2e");
  await page.getByRole("button", { name: "Create token" }).click();
  await expect(page.getByRole("textbox", { name: "Token" })).toHaveValue(/^cwh_pat_/);
  await page.getByRole("button", { name: "Done" }).click();
  await expect(page.getByText("e2e")).toBeVisible();

  await page.goto("/boss");
  await page.getByRole("button", { name: /New Repository/ }).first().click();
  await page.getByLabel("Name").fill("atlas-api");
  await page.getByLabel("Description").fill("The API");
  await page.getByRole("button", { name: "Create Repository" }).click();
  await expect(page).toHaveURL(/\/boss\/atlas-api$/);
  await expect(page.getByText("Quick setup")).toBeVisible();
  await expect(page.getByLabel("HTTP clone URL")).toHaveValue(/\/boss\/atlas-api\.git$/);
});
