import AxeBuilder from "@axe-core/playwright";
import { expect, test } from "@playwright/test";

// Runs last (file-name order: numeric prefix): "boss" exists. Demo of M12: push a Pipeline and see its Job graph and triggers, simulate events,
// then push a broken version and see the error on its line, the red status on the commit and a clean fix.
test.describe.configure({ mode: "serial" });

const good = `version: 1
name: ci
on:
  push:
    branches: [main]
  manual:
    inputs:
      race: { type: bool, default: false }
jobs:
  lint:
    steps:
      - run: go vet ./...
  test:
    name: test (go \${ matrix.go })
    needs: [lint]
    matrix:
      go: ["1.22", "1.23"]
    steps:
      - run: go test ./...
`;

test("Pipeline graph, simulator, and the error on the exact line with a red commit status", async ({ page, request }) => {
  await page.goto("/sign-in");
  await page.getByLabel("Username or email").fill("boss");
  await page.getByLabel("Password").fill("correct horse battery");
  await page.getByRole("button", { name: "Sign in" }).click();
  await expect(page).toHaveURL(/\/$/);
  await page.goto("/settings/tokens");
  await page.getByRole("button", { name: "New token" }).click();
  await page.getByLabel("Name").fill("pipelines");
  await page.getByRole("button", { name: "Create token" }).click();
  const token = await page.getByRole("textbox", { name: "Token" }).inputValue();
  await page.getByRole("button", { name: "Done" }).click();
  const auth = { Authorization: `Bearer ${token}` };
  expect((await request.post("/api/v1/repos", { headers: auth, data: { name: "pipes", readme: true, visibility: "public" } })).status()).toBe(201);
  const put = (content: string, sha?: string) => request.put("/api/v1/repos/boss/pipes/contents/.clawhammer/pipeline.yaml", { headers: auth, data: { message: "pipeline", content: btoa(content), sha } });
  const r1 = await put(good);
  expect(r1.status()).toBe(201);

  // Graph with the ×2 matrix node, triggers and a simulated push.
  await page.goto("/boss/pipes/runs");
  await page.getByRole("link", { name: /ci/ }).first().click();
  await expect(page).toHaveURL(/\/boss\/pipes\/runs\/pipelines\/pipeline$/);
  await expect(page.getByRole("group", { name: "Job graph" })).toBeVisible();
  await expect(page.getByText("×2")).toBeVisible();
  expect((await new AxeBuilder({ page }).analyze()).violations.filter((v) => v.impact === "critical" || v.impact === "serious")).toEqual([]);
  await page.getByRole("tab", { name: "Triggers" }).click();
  await expect(page.getByRole("list", { name: "Triggers" })).toBeVisible();
  await page.getByRole("button", { name: "Simulate" }).click();
  await expect(page.getByLabel("Planned Jobs")).toContainText("test (go 1.22)");

  // Broken version: unknown key on line 2.
  const sha = (await (await request.get("/api/v1/repos/boss/pipes/contents/.clawhammer/pipeline.yaml", { headers: auth })).json()).sha as string;
  const bad = good.replace("name: ci", "bogus: 1\nname: ci");
  const r2 = await put(bad, sha);
  expect(r2.status()).toBe(200);
  const commit = (await r2.json()).commit as string;
  await page.goto("/boss/pipes/runs/pipelines/pipeline");
  await expect(page.getByText("parse.unknown_key")).toBeVisible();
  await expect(page.getByText(/2:1/).first()).toBeVisible();
  await expect(page.locator("#L2")).toHaveClass(/hl/);
  await page.getByText(/2:1/).first().click();
  await expect(page.locator("#L2")).toHaveClass(/flash/);
  // The red status is on that commit, not on the previous one.
  const st = await (await request.get(`/api/v1/repos/boss/pipes/commits/${commit}/statuses`, { headers: auth })).json();
  expect(st.state).toBe("failure");
  await page.goto("/boss/pipes/commits/main");
  await expect(page.getByRole("img", { name: "err" }).first()).toBeVisible();

  // Fix it: the new commit is clean.
  const sha2 = (await (await request.get("/api/v1/repos/boss/pipes/contents/.clawhammer/pipeline.yaml", { headers: auth })).json()).sha as string;
  const fixed = await put(good, sha2);
  const c3 = (await fixed.json()).commit as string;
  expect((await (await request.get(`/api/v1/repos/boss/pipes/commits/${c3}/statuses`, { headers: auth })).json()).state).toBeUndefined();
});
