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

  await page.getByRole("button", { name: "Create" }).click();
  await page.getByRole("menuitem", { name: /New Repository/ }).click();
  await page.getByLabel("Name").fill("quickstart");
  await page.getByLabel("Description").fill("The API");
  await page.getByRole("checkbox", { name: "Add a README file" }).uncheck(); // the empty-Repository setup needs an empty Repository
  await page.getByRole("button", { name: "Create Repository" }).click();
  await expect(page).toHaveURL(/\/boss\/quickstart$/);
  await expect(page.getByText("Quick setup")).toBeVisible();
  await expect(page.getByRole("textbox", { name: "HTTP clone URL" })).toHaveValue(/\/boss\/quickstart\.git$/);
});
