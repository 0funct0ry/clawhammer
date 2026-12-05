import { expect, test, type Page } from "@playwright/test";

// Runs first (file-name order: numeric prefix) against a fresh instance: setup → sign out → sign in → invite → register.
test.describe.configure({ mode: "serial" });

const ADMIN = { username: "boss", email: "boss@example.com", password: "correct horse battery" };

async function signOut(page: Page) {
  await page.getByRole("button", { name: "Account menu" }).click();
  await page.getByRole("menuitem", { name: "Sign out" }).click();
  await expect(page).toHaveURL(/\/sign-in$/);
}

test("before setup the API is gated and the UI sends you to /setup", async ({ page, request }) => {
  expect((await request.get("/api/v1/meta")).status()).toBe(503);
  expect((await request.get("/healthz")).status()).toBe(200);
  await page.goto("/");
  await expect(page).toHaveURL(/\/setup$/);
  await expect(page.getByRole("heading", { name: "Set up clawhammer" })).toBeVisible();
});

test("fresh instance: setup, sign out, sign in", async ({ page }) => {
  await page.goto("/setup");
  await page.getByLabel("Username").fill(ADMIN.username);
  await page.getByLabel("Email").fill(ADMIN.email);
  await page.getByLabel("Password").fill(ADMIN.password);
  await page.getByRole("button", { name: "Finish setup" }).click();
  await expect(page).toHaveURL(/\/$/);
  await expect(page.getByRole("heading", { level: 1 })).toContainText("boss");

  await signOut(page);
  await page.getByLabel("Username or email").fill(ADMIN.username);
  await page.getByLabel("Password").fill("wrong password!!");
  await page.getByRole("button", { name: "Sign in" }).click();
  await expect(page.getByRole("alert")).toContainText("invalid username or password");
  await page.getByLabel("Password").fill(ADMIN.password);
  await page.getByRole("button", { name: "Sign in" }).click();
  await expect(page).toHaveURL(/\/$/);

  await page.goto("/setup");
  await expect(page).toHaveURL(/\/$/); // setup page is gone once complete
});

test("admin creates an invite; a second user registers and has a profile", async ({ page, browser }) => {
  await page.goto("/sign-in");
  await page.getByLabel("Username or email").fill(ADMIN.username);
  await page.getByLabel("Password").fill(ADMIN.password);
  await page.getByRole("button", { name: "Sign in" }).click();
  await expect(page).toHaveURL(/\/$/);
  await page.goto("/admin/invites");
  await page.getByRole("button", { name: "Create invite link" }).click();
  const link = await page.getByLabel("Invite URL").inputValue();
  expect(link).toContain("/register?invite=");

  const ctx = await browser.newContext();
  const p2 = await ctx.newPage();
  await p2.goto(new URL(link).pathname + new URL(link).search);
  await expect(p2.getByRole("heading", { name: "Create your account" })).toBeVisible();
  await p2.getByLabel("Username").fill("bob");
  await p2.getByLabel("Email").fill("bob@example.com");
  await p2.getByLabel("Password").fill("another long password");
  await p2.getByRole("button", { name: "Create account" }).click();
  await expect(p2).toHaveURL(/\/$/);
  await p2.goto("/bob");
  await expect(p2.getByText("@bob")).toBeVisible();
  await p2.getByRole("tab", { name: "Repositories" }).click();
  await expect(p2.getByText("No Repositories yet")).toBeVisible();
  await p2.getByRole("button", { name: "Account menu" }).click();
  await expect(p2.getByRole("menuitem", { name: "Sign out" })).toBeVisible();
  await expect(p2.getByRole("menuitem", { name: "Site administration" })).toHaveCount(0); // not an admin: menu entry hidden
  await ctx.close();
});
