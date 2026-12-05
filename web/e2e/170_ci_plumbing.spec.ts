import AxeBuilder from "@axe-core/playwright";
import { expect, test, type Page } from "@playwright/test";
import { createHmac } from "node:crypto";

// Demo of M14 without a container runtime: add a Secret through the UI (the value is never shown again), trigger a
// Pipeline with a signed webhook, fire a schedule with "Run now", and register a standalone Runner with a token.
// Jobs stay queued without Docker; everything here is about the plumbing around them.
test.describe.configure({ mode: "serial" });

const SECRET = "whsec-e2e-0123456789";
const pipeline = `version: 1
name: ci
on:
  webhook:
    secret: HOOK_SECRET
  schedule:
    - cron: "0 2 * * *"
jobs:
  build:
    runner: [e2e-only]
    artifacts:
      - name: dist
        paths: ["dist/**"]
    steps:
      - run: echo "token is \${ secrets.HOOK_SECRET }"
`;

async function serious(page: Page) {
  const r = await new AxeBuilder({ page }).exclude(".toast-item").analyze() /* toasts fade in: axe would sample mid-animation colours */;
  expect(r.violations.filter((v) => v.impact === "critical" || v.impact === "serious")).toEqual([]);
}

// Each test gets a fresh browser context: sign the page in through the API ("boss" exists since 010_foundation.spec.ts).
test.beforeEach(async ({ page }) => {
  const r = await page.request.post("/api/v1/auth/sign-in", { data: { login: "boss", password: "correct horse battery" } });
  expect(r.ok()).toBeTruthy();
});

test("Secrets and Variables: write-only Secret, readable Variable", async ({ page, request }) => {
  await page.goto("/settings/tokens");
  await page.getByRole("button", { name: "New token" }).click();
  await page.getByLabel("Name").fill("ci-plumbing");
  await page.getByRole("button", { name: "Create token" }).click();
  const token = await page.getByRole("textbox", { name: "Token" }).inputValue();
  await page.getByRole("button", { name: "Done" }).click();
  const auth = { Authorization: `Bearer ${token}` };
  expect((await request.post("/api/v1/repos", { headers: auth, data: { name: "ci-demo", readme: true, visibility: "public" } })).status()).toBe(201);
  expect((await request.put("/api/v1/repos/boss/ci-demo/contents/.clawhammer/pipelines/ci.yaml", { headers: auth, data: { message: "pipeline", content: btoa(pipeline) } })).status()).toBe(201);

  await page.goto("/boss/ci-demo/settings/secrets");
  await expect(page.getByText("No Secrets yet")).toBeVisible();
  await page.getByRole("button", { name: "New secret" }).click();
  await page.getByLabel("Name").fill("hook_secret");
  await page.getByLabel("Value").fill(SECRET);
  await page.getByRole("button", { name: "Add secret" }).click();
  await expect(page.getByRole("cell", { name: "HOOK_SECRET", exact: true })).toBeVisible();
  await expect(page.getByText(SECRET)).toHaveCount(0);
  await serious(page);
  // the API never returns it either
  const list = await request.get("/api/v1/repos/boss/ci-demo/secrets", { headers: auth });
  expect(await list.text()).not.toContain(SECRET);

  await page.goto("/boss/ci-demo/settings/variables");
  await page.getByRole("button", { name: "New variable" }).click();
  await page.getByLabel("Name").fill("region");
  await page.getByLabel("Value").fill("eu-west");
  await page.getByRole("button", { name: "Add variable" }).click();
  await expect(page.getByText("eu-west")).toBeVisible();
});

test("signed webhook starts a Run; a bad signature does not", async ({ page, request }) => {
  const body = JSON.stringify({ any: "payload" });
  const sig = "sha256=" + createHmac("sha256", SECRET).update(body).digest("hex");
  const url = "/api/v1/repos/boss/ci-demo/pipelines/ci/hooks";
  expect((await request.post(url, { data: body, headers: { "X-Clawhammer-Signature": "sha256=00" } })).status()).toBe(401);
  const ok = await request.post(url, { data: body, headers: { "X-Clawhammer-Signature": sig, "X-Clawhammer-Delivery": "e2e-1" } });
  expect(ok.status()).toBe(202);
  const run = (await ok.json()).run;
  expect(run.number).toBe(1);
  // the same delivery id returns the same Run instead of starting another
  const again = await request.post(url, { data: body, headers: { "X-Clawhammer-Signature": sig, "X-Clawhammer-Delivery": "e2e-1" } });
  expect((await again.json()).run.number).toBe(1);

  await page.goto("/boss/ci-demo/runs/1");
  await expect(page.getByRole("heading", { name: /Webhook run/ })).toBeVisible();
  await page.getByRole("tab", { name: "Artifacts" }).click();
  await expect(page.getByText(/produced no Artifacts/)).toBeVisible();
  await serious(page);
});

test("Triggers tab: next fire time and Run now", async ({ page }) => {
  await page.goto("/boss/ci-demo/runs/pipelines/ci");
  await page.getByRole("tab", { name: "Triggers" }).click();
  await expect(page.getByRole("list", { name: "Schedules" })).toContainText("0 2 * * *");
  await expect(page.getByText(/Next:/)).toBeVisible();
  await page.getByRole("button", { name: "Run schedule #1 now" }).click();
  await expect(page.getByRole("link", { name: /Run #\d+/ })).toBeVisible();
  await serious(page);
  await page.goto("/boss/ci-demo/runs/2");
  await expect(page.getByRole("heading", { name: /Scheduled run \(manual\)/ })).toBeVisible();
});

test("Runners: New Runner shows a one-time command and the Runner registers", async ({ page, request }) => {
  await page.goto("/boss/ci-demo/settings/runners");
  await expect(page.getByRole("row", { name: /^embedded/ })).toBeVisible(); // only the embedded Runner so far
  await expect(page.getByText("e2e-box")).toHaveCount(0);
  await page.getByRole("button", { name: "New Runner" }).click();
  await page.getByRole("button", { name: "Generate token" }).click();
  const command = await page.getByRole("textbox", { name: "Register command" }).inputValue();
  expect(command).toMatch(/clawhammer runner register --url \S+ --token cwrt_\S+/);
  await expect(page.getByText(/shown only once/)).toBeVisible();
  await serious(page);
  await page.getByRole("button", { name: "Done" }).click();

  const regToken = command.split("--token ")[1];
  const h = { "X-Clawhammer-Protocol": "1" };
  expect((await request.post("/api/v1/runner/register", { headers: { "X-Clawhammer-Protocol": "2" }, data: { token: regToken, protocol: 1 } })).status()).toBe(426);
  const reg = await request.post("/api/v1/runner/register", { headers: h, data: { token: regToken, name: "e2e-box", labels: ["e2e-only"], max_concurrency: 1, protocol: 1, executor: "docker" } });
  expect(reg.status()).toBe(200);
  const { runner_token } = await reg.json();
  // single use
  expect((await request.post("/api/v1/runner/register", { headers: h, data: { token: regToken, protocol: 1 } })).status()).toBe(403);

  // it polls with its label and takes the queued Job (Runs 1 and 2 need `e2e-only`)
  const claim = await request.post("/api/v1/runner/claim?wait=5", { headers: { ...h, Authorization: `Bearer ${runner_token}` }, data: { status: "online", labels: ["e2e-only"] } });
  expect(claim.status()).toBe(200);
  expect((await claim.json()).steps[0].run).toContain("token is ");

  await page.goto("/boss/ci-demo/settings/runners");
  await expect(page.getByText("e2e-box")).toBeVisible();
  await expect(page.getByText("e2e-only").first()).toBeVisible();
  await serious(page);
  await page.getByRole("button", { name: "Actions for e2e-box" }).click();
  await page.getByRole("menuitem", { name: "Remove…" }).click();
  await page.getByRole("dialog").getByRole("button", { name: "Remove Runner" }).click();
  await expect(page.getByText("e2e-box")).toHaveCount(0);
  // its token stops working at once
  expect((await request.post("/api/v1/runner/claim?wait=1", { headers: { ...h, Authorization: `Bearer ${runner_token}` }, data: {} })).status()).toBe(401);
});
