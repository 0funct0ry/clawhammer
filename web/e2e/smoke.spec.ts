import { expect, test } from "@playwright/test";

const b = "/northwind/atlas-api";
const routes = [
  "/", "/northwind", "/boss", "/settings", "/settings/password", "/settings/keys", "/admin/users", "/admin/invites", b, `${b}/blob/internal/retry/backoff.go`, `${b}/commits`, `${b}/branches`,
  `${b}/issues`, `${b}/issues/42`, `${b}/pulls`, `${b}/pulls/57`, `${b}/pulls/57/files`, `${b}/pulls/57/trajectory`,
  `${b}/runs`, `${b}/runs/318`, `${b}/runs/318/jobs/test-1.22`, `${b}/releases`, `${b}/leases`, `${b}/settings/agents`,
  "/agents", "/northwind/-/agents/scout", "/admin", "/admin/runners",
];

test.beforeEach(async ({ request }) => {
  // foundation.spec.ts ran first and created this admin on the fresh instance.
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
  await expect(page).toHaveURL(/\/northwind\/atlas-api\/issues$/);
  await page.keyboard.press("Control+k");
  await page.getByLabel("Command").fill("runs");
  await page.keyboard.press("Enter");
  await expect(page).toHaveURL(/\/runs$/);
});
