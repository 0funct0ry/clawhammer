import AxeBuilder from "@axe-core/playwright";
import { expect, test } from "@playwright/test";

// M19 MCP: Settings › Tokens › "Use with an agent" generates a token and a client snippet, and the token works on /mcp.
test("use with an agent: generate a token and snippet, then call the MCP endpoint with it", async ({ page, request }) => {
  page.setDefaultTimeout(15000);
  await page.goto("/sign-in");
  await page.getByLabel("Username or email").fill("boss");
  await page.getByLabel("Password").fill("correct horse battery");
  await page.getByRole("button", { name: "Sign in" }).click();
  await expect(page).toHaveURL(/\/$/);

  for (const theme of ["light", "dark"] as const) {
    await page.emulateMedia({ colorScheme: theme });
    await page.goto("/settings/tokens");
    await page.getByRole("button", { name: "Use with an agent" }).click();
    await expect(page.getByRole("dialog", { name: "Use with an agent" })).toBeVisible();
    const bad = (await new AxeBuilder({ page }).analyze()).violations.filter((v) => v.impact === "critical" || v.impact === "serious");
    expect(bad, `axe (${theme})`).toEqual([]);
    await page.keyboard.press("Escape");
  }

  await page.goto("/settings/tokens");
  await page.getByRole("button", { name: "Use with an agent" }).click();
  await page.getByRole("button", { name: "Generate token and snippet" }).click();
  await expect(page.getByRole("alert").first()).toContainText("shown once");
  const snippet = await page.getByRole("textbox", { name: "Run once in your terminal" }).inputValue();
  const token = /Bearer (\S+?)"/.exec(snippet)?.[1] ?? "";
  expect(token).not.toBe("");
  expect(snippet).toContain("claude mcp add --transport http clawhammer");

  const init = await request.post("/mcp", {
    headers: { Authorization: `Bearer ${token}`, Accept: "application/json, text/event-stream", "Content-Type": "application/json" },
    data: { jsonrpc: "2.0", id: 1, method: "initialize", params: { protocolVersion: "2025-06-18", capabilities: {}, clientInfo: { name: "e2e", version: "0" } } },
  });
  expect(init.status()).toBe(200);
  expect(await init.text()).toContain("serverInfo");
  await page.getByRole("button", { name: "Done" }).click();
});
