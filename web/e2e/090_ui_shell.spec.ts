import { expect, test } from "@playwright/test";

// M10.3 UI-SHELL. Runs after the foundation/repos specs: "boss" exists with boss/atlas-api and boss/pulls-demo.
const routes = ["/", "/issues", "/pulls", "/milestones", "/explore/repos", "/explore/users", "/explore/orgs", "/new/repo", "/new/org", "/new/migrate", "/no/such/page/here"];

test.beforeEach(async ({ page }) => {
  const r = await page.request.post("/api/v1/auth/sign-in", { data: { login: "boss", password: "correct horse battery" } });
  expect(r.ok()).toBeTruthy();
});

for (const theme of ["light", "dark"] as const) {
  for (const r of routes) {
    test(`${r} renders in the ${theme} theme with the top bar and no rail`, async ({ page }) => {
      await page.emulateMedia({ colorScheme: theme });
      const errors: string[] = [];
      page.on("console", (m) => m.type() === "error" && !/404|Failed to load resource/.test(m.text()) && errors.push(m.text()));
      await page.goto(r);
      await expect(page.getByRole("navigation", { name: "Primary" })).toBeVisible();
      await expect(page.locator(".rail")).toHaveCount(0);
      await expect(page.locator("main#main")).not.toBeEmpty();
      expect(errors).toEqual([]);
    });
  }
}

test("dashboard shows real Repositories and the feed; Explore finds a Repository", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByRole("link", { name: "boss/atlas-api private", exact: true })).toBeVisible();
  await expect(page.getByText("Activity", { exact: true })).toBeVisible();
  await expect(page.locator("body")).not.toContainText(/orbit-web/);
  await page.goto("/explore/repos");
  await page.getByLabel("Search repositories…").fill("atlas");
  await expect(page.getByRole("link", { name: "boss/atlas-api" })).toBeVisible();
});

test("the palette jumps to a Repository and New Repository is a full page", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByRole("button", { name: "Account menu" })).toBeVisible(); // shell (and its key handler) mounted
  await page.keyboard.press("Control+k");
  await page.getByRole("textbox", { name: "Command" }).fill("atlas");
  await page.getByRole("option", { name: "boss/atlas-api" }).first().click();
  await expect(page).toHaveURL(/\/boss\/atlas-api$/);
  await page.goto("/new/repo");
  await page.getByLabel("Repository name").fill("shell-demo");
  await page.getByRole("button", { name: "Create Repository" }).click();
  await expect(page).toHaveURL(/\/boss\/shell-demo$/);
  await page.goto("/");
  await expect(page.getByRole("link", { name: "boss/shell-demo", exact: true })).toBeVisible();
});
