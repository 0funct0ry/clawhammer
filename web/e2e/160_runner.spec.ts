import AxeBuilder from "@axe-core/playwright";
import { expect, test } from "@playwright/test";

// Demo of M13 without needing a container runtime: start a Pipeline from the Run Pipeline dialog, watch the Run page, and open the
// global Runs list. With Docker or Podman reachable the Job also runs and goes green; without one it stays queued under the
// "No container runtime reachable" banner. Either way the pages must be accessible.
test.describe.configure({ mode: "serial" });

const pipeline = `version: 1
name: demo
on:
  manual:
    inputs:
      who: { type: string, default: world }
jobs:
  hello:
    steps:
      - run: echo hello \${ inputs.who }
`;

test("Run Pipeline dialog, Run page, Runs lists and cancel", async ({ page, request }) => {
  await page.goto("/sign-in");
  await page.getByLabel("Username or email").fill("boss");
  await page.getByLabel("Password").fill("correct horse battery");
  await page.getByRole("button", { name: "Sign in" }).click();
  await expect(page).toHaveURL(/\/$/);
  await page.goto("/settings/tokens");
  await page.getByRole("button", { name: "New token" }).click();
  await page.getByLabel("Name").fill("runner");
  await page.getByRole("button", { name: "Create token" }).click();
  const token = await page.getByRole("textbox", { name: "Token" }).inputValue();
  await page.getByRole("button", { name: "Done" }).click();
  const auth = { Authorization: `Bearer ${token}` };
  expect((await request.post("/api/v1/repos", { headers: auth, data: { name: "runs-demo", readme: true, visibility: "public" } })).status()).toBe(201);
  const put = await request.put("/api/v1/repos/boss/runs-demo/contents/.clawhammer/pipeline.yaml", { headers: auth, data: { message: "pipeline", content: btoa(pipeline) } });
  expect(put.status()).toBe(201);

  // Start it from the dialog.
  await page.goto("/boss/runs-demo/runs");
  await page.getByRole("button", { name: "Run Pipeline" }).click();
  await expect(page.getByRole("dialog", { name: "Run Pipeline" })).toBeVisible();
  await expect(page.getByLabel("who")).toHaveValue("world");
  await page.getByLabel("who").fill("clawhammer");
  await page.getByRole("dialog").getByRole("button", { name: "Run Pipeline" }).click();
  await expect(page).toHaveURL(/\/boss\/runs-demo\/runs\/1$/);
  await expect(page.getByRole("heading", { name: /Manual run/ })).toBeVisible();
  await expect(page.getByRole("button", { name: /Job hello/ })).toBeVisible();
  expect((await new AxeBuilder({ page }).analyze()).violations.filter((v) => v.impact === "critical" || v.impact === "serious")).toEqual([]);
  await page.getByRole("tab", { name: "Pipeline source" }).click();
  await expect(page.getByText("hello", { exact: false }).first()).toBeVisible();

  // Both Runs lists show it.
  await page.goto("/boss/runs-demo/runs");
  await expect(page.getByText(/demo #1/)).toBeVisible();
  expect((await new AxeBuilder({ page }).analyze()).violations.filter((v) => v.impact === "critical" || v.impact === "serious")).toEqual([]);
  await page.goto("/runs");
  await expect(page.getByText(/boss\/runs-demo · demo #1/)).toBeVisible();

  // Start a second Run through the API and cancel it from the Run page (a live Run only: skip when the first already finished).
  const second = await request.post("/api/v1/repos/boss/runs-demo/pipelines/pipeline/runs", { headers: auth, data: {} });
  expect(second.status()).toBe(201);
  await page.goto("/boss/runs-demo/runs/2");
  const cancel = page.getByRole("button", { name: "Cancel" });
  if (await cancel.isVisible()) {
    await cancel.click();
    await page.getByRole("button", { name: "Cancel Run" }).click();
    await expect(page.getByText("cancelled").first()).toBeVisible();
  }
});
