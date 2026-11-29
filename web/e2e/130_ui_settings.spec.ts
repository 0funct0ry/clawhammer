import { expect, test } from "@playwright/test";

// M10.6 UI-SETTINGS. Runs last (file-name order: numeric prefix) with "boss", "bob" and the "northwind" Organization already created.
// Repository settings (rename, typed-confirm delete), Organization Members (invite), profile (pin) and site admin (repo.gc).
test.describe.configure({ mode: "serial" });

test("settings: rename and delete a repository, invite a member, pin a repository, run repo.gc", async ({ page, request }) => {
  page.setDefaultTimeout(15000);
  await page.goto("/sign-in");
  await page.getByLabel("Username or email").fill("boss");
  await page.getByLabel("Password").fill("correct horse battery");
  await page.getByRole("button", { name: "Sign in" }).click();
  await expect(page).toHaveURL(/\/$/);

  await page.goto("/settings/tokens");
  await page.getByRole("button", { name: "New token" }).click();
  await page.getByLabel("Name").fill("settings");
  await page.getByRole("button", { name: "Create token" }).click();
  const token = await page.getByRole("textbox", { name: "Token" }).inputValue();
  await page.getByRole("button", { name: "Done" }).click();
  const auth = { Authorization: `Bearer ${token}` };
  expect((await request.post("/api/v1/repos", { headers: auth, data: { name: "settings-demo" } })).status()).toBe(201);

  // Rename through Repository settings, then delete with the typed confirmation.
  await page.goto("/boss/settings-demo/settings");
  await page.getByLabel("Rename", { exact: true }).fill("settings-renamed");
  await page.getByRole("button", { name: "Rename", exact: true }).click();
  await expect(page).toHaveURL(/\/boss\/settings-renamed\/settings$/);
  await page.getByRole("button", { name: "Delete", exact: true }).click();
  const confirm = page.getByRole("dialog").getByRole("button", { name: "Delete", exact: true });
  await expect(confirm).toBeDisabled();
  await page.getByRole("dialog").getByRole("textbox").fill("boss/settings-renamed");
  await confirm.click();
  await expect(page).toHaveURL(/\/$/);
  expect((await request.get("/api/v1/repos/boss/settings-renamed", { headers: auth })).status()).toBe(404);

  // Invite bob to the Organization from the Members tab.
  await page.goto("/northwind/-/members");
  await page.getByRole("button", { name: "Invite" }).click();
  await page.getByRole("dialog").getByLabel("Username").fill("bob");
  await page.getByRole("dialog").getByRole("button", { name: "Invite" }).click();
  await expect(page.getByRole("link", { name: "bob" })).toBeVisible();

  // Pin a repository on the profile.
  expect((await request.post("/api/v1/repos", { headers: auth, data: { name: "pin-me" } })).status()).toBe(201);
  await page.goto("/boss");
  await page.getByRole("button", { name: "Repositories" }).click();
  await page.getByRole("button", { name: "Pin pin-me" }).click();
  await page.getByRole("button", { name: "Overview" }).click();
  await expect(page.getByText("pin-me")).toBeVisible();

  // Run repo.gc from site administration and see it complete.
  await page.goto("/admin/dashboard");
  await page.getByRole("button", { name: "repo.gc" }).click();
  await expect(page.getByText("done").first()).toBeVisible();
});
