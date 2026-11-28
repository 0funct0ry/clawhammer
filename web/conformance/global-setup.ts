import { execFileSync } from "node:child_process";
import { mkdtempSync, mkdirSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { ADMIN, EMPTY_REPO, ORG, PORT, REPO } from "./seed-data";


/** Seeds the instance with the mockup dataset: setup, an Organization with a Repository (history, branches, a Pull Request, Issues, labels, a milestone), an empty Repository, then saves the signed-in storage state. */
export default async function globalSetup() {
  const base = `http://127.0.0.1:${process.env.CWH_CONFORMANCE_PORT ?? PORT}`;
  const jar: string[] = [];
  let csrf = "";
  let token = "";
  const call = async (method: string, path: string, body?: unknown, bearer = false) => {
    const headers: Record<string, string> = { "Content-Type": "application/json", Accept: "application/json" };
    if (bearer) headers.Authorization = `Bearer ${token}`;
    else { headers.Cookie = jar.join("; "); if (csrf) headers["X-Clawhammer-CSRF"] = csrf; }
    const res = await fetch(`${base}/api/v1${path}`, { method, headers, body: body === undefined ? undefined : JSON.stringify(body) });
    for (const c of res.headers.getSetCookie?.() ?? []) jar.push(c.split(";")[0]);
    return res;
  };
  const must = async (what: string, p: Promise<{ status: number; json(): Promise<any> }>, ok = [200, 201, 204]) => {
    const r = await p;
    if (!ok.includes(r.status)) throw new Error(`seed: ${what} -> ${r.status}`);
    return r;
  };

  const s = await must("setup", call("POST", "/setup", { username: ADMIN.username, email: ADMIN.email, password: ADMIN.password, public_url: base }));
  csrf = (await s.json()).csrf;
  token = (await (await must("token", call("POST", "/user/tokens", { name: "seed", scopes: ["repo:admin", "issues:write", "org:admin"] }))).json()).secret;
  await must("org", call("POST", "/orgs", { slug: ORG, display_name: "Northwind", description: "Northwind Traders engineering" }, true));
  await must("repo", call("POST", `/orgs/${ORG}/repos`, { name: REPO, description: "Atlas API service", visibility: "public" }, true));
  await must("empty repo", call("POST", `/orgs/${ORG}/repos`, { name: EMPTY_REPO, visibility: "public" }, true));

  const dir = mkdtempSync(join(tmpdir(), "cwh-conf-"));
  const date = "2026-11-20T10:00:00Z";
  const git = (...a: string[]) => execFileSync("git", ["-c", "user.name=Daniel Brooks", "-c", `user.email=${ADMIN.email}`, "-c", "commit.gpgsign=false", ...a],
    { cwd: dir, env: { ...process.env, GIT_TERMINAL_PROMPT: "0", GIT_AUTHOR_DATE: date, GIT_COMMITTER_DATE: date } });
  const remote = `http://${ADMIN.username}:${token}@${new URL(base).host}/${ORG}/${REPO}.git`;
  git("init", "-q", "-b", "main");
  mkdirSync(join(dir, "internal/retry"), { recursive: true });
  writeFileSync(join(dir, "README.md"), "# atlas-api\n\nThe Atlas API service.\n\n```sh\nmake build\n```\n");
  writeFileSync(join(dir, "main.go"), "package main\n\nfunc main() {\n\tprintln(\"atlas\")\n}\n");
  writeFileSync(join(dir, "internal/retry/retry.go"), "package retry\n\n// Do runs f up to n times.\nfunc Do(n int, f func() error) error {\n\tvar err error\n\tfor i := 0; i < n; i++ {\n\t\tif err = f(); err == nil {\n\t\t\treturn nil\n\t\t}\n\t}\n\treturn err\n}\n");
  git("add", "-A");
  git("commit", "-qm", "Initial commit");
  git("push", "-q", remote, "main");
  git("tag", "v0.1.0");
  git("push", "-q", remote, "v0.1.0");
  git("checkout", "-q", "-b", "fix/retry-backoff");
  writeFileSync(join(dir, "internal/retry/retry.go"), "package retry\n\nimport \"time\"\n\n// Do runs f up to n times with a growing pause.\nfunc Do(n int, f func() error) error {\n\tvar err error\n\tfor i := 0; i < n; i++ {\n\t\tif err = f(); err == nil {\n\t\t\treturn nil\n\t\t}\n\t\ttime.Sleep(time.Duration(i+1) * 10 * time.Millisecond)\n\t}\n\treturn err\n}\n");
  git("add", "-A");
  git("commit", "-qm", "Back off between retries\n\nFixes #1");
  git("push", "-q", remote, "fix/retry-backoff");

  const r = `/repos/${ORG}/${REPO}`;
  await must("milestone", call("POST", `${r}/milestones`, { title: "v1.0", description: "First stable release" }, true));
  await must("issue 1", call("POST", `${r}/issues`, { title: "Retry loop hammers a failing upstream", body: "The retry helper has no backoff.\n\n- [ ] add backoff\n- [ ] add jitter", labels: ["bug"] }, true));
  await must("issue 2", call("POST", `${r}/issues`, { title: "Document the make targets", labels: ["documentation"] }, true));
  await must("comment", call("POST", `${r}/issues/1/comments`, { body: "Confirmed on staging." }, true));
  await must("pull", call("POST", `${r}/pulls`, { title: "Back off between retries", body: "Adds a growing pause.\n\nFixes #1", head: "fix/retry-backoff", base: "main" }, true), [200, 201]);

  // Signed-in browser state for every spec.
  const { chromium } = await import("@playwright/test");
  const browser = await chromium.launch({ executablePath: process.env.CWH_CHROMIUM || undefined });
  const ctx = await browser.newContext({ baseURL: base });
  const page = await ctx.newPage();
  await page.goto("/sign-in");
  await page.getByLabel("Username or email").fill(ADMIN.username);
  await page.getByLabel("Password").fill(ADMIN.password);
  await page.getByRole("button", { name: "Sign in" }).click();
  await page.waitForURL(/\/$/);
  await ctx.storageState({ path: "conformance/.auth.json" });
  await browser.close();
}
