import { expect, test } from "@playwright/test";

// Earlier specs created boss/atlas-api (empty) and boss/pulls-demo (Pull Request #2).
const b = "/boss/atlas-api";
const p = "/boss/pulls-demo";
const routes = [
  "/", "/boss", "/settings", "/settings/security", "/settings/keys", "/admin/users", "/admin/invites",
  "/issues", "/pulls", "/milestones", "/explore/repos", "/new/repo", "/notifications", "/-/starred", "/runs", "/leases", "/agents", "/admin", "/admin/runners",
  b, `${b}/issues`, `${b}/pulls`, `${b}/runs`, `${b}/runs/1`, `${b}/releases`, `${b}/releases/new`, `${b}/pipeline/edit`, `${b}/edit/main/README.md`, `${b}/new/main`, `${b}/leases`, `${b}/settings`, `${b}/settings/secrets`, `${b}/settings/webhooks`, `${b}/settings/agents`,
  p, `${p}/commits`, `${p}/branches`, `${p}/blob/main/README.md`, `${p}/pulls/2`, `${p}/pulls/2/files`, `${p}/pulls/2/trajectory`,
];

test.beforeEach(async ({ request }) => {
  // 010_foundation.spec.ts ran first and created this admin on the fresh instance.
  const r = await request.post("/api/v1/auth/sign-in", { data: { login: "boss", password: "correct horse battery" } });
  expect(r.ok()).toBeTruthy();
});

for (const r of routes) {
  test(`route ${r} renders without console errors`, async ({ page }) => {
    const errors: string[] = [];
    page.on("console", (m) => m.type() === "error" && errors.push(m.text()));
    await page.goto(r);
    await expect(page.locator("#root")).not.toBeEmpty();
    expect(errors).toEqual([]);
  });
}

test("keyboard: palette and g-navigation", async ({ page }) => {
  await page.goto("/");
  await page.keyboard.press("g");
  await page.keyboard.press("i");
  await expect(page).toHaveURL(/\/issues$/);
  await page.keyboard.press("Control+k");
  await page.getByLabel("Command").fill("runs");
  await page.keyboard.press("Enter");
  await expect(page).toHaveURL(/\/runs$/);
});
