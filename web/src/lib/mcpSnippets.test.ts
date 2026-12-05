import { buildSnippet, capabilities, endpoint, PRESETS, stdioArgs, TOKEN_PLACEHOLDER, type AgentClient, type AgentTransport } from "./mcpSnippets";

const base = { serverUrl: "https://git.example.com/", token: "cwh_pat_abc" };
const text = (client: AgentClient, transport: AgentTransport, extra = {}) => buildSnippet({ ...base, client, transport, ...extra }).map((p) => p.text).join("\n---\n");

it("builds the endpoint with narrowing", () => {
  expect(endpoint({ serverUrl: "https://g.io/" })).toBe("https://g.io/mcp");
  expect(endpoint({ serverUrl: "https://g.io", path: "/x", toolsets: ["issues", "pulls"], readOnly: true })).toBe("https://g.io/x?toolsets=issues,pulls&readonly=1");
  expect(stdioArgs({ toolsets: ["issues"], readOnly: true })).toEqual(["mcp", "--toolsets", "issues", "--read-only"]);
});

it("Claude Code snippets", () => {
  expect(text("claude-code", "http")).toBe('claude mcp add --transport http clawhammer "https://git.example.com/mcp" --header "Authorization: Bearer cwh_pat_abc"');
  expect(text("claude-code", "stdio", { readOnly: true })).toBe('claude mcp add clawhammer -e CLAWHAMMER_HOST="https://git.example.com" -e CLAWHAMMER_TOKEN="cwh_pat_abc" -- clawhammer mcp --read-only');
});

it("Cursor snippets", () => {
  expect(JSON.parse(text("cursor", "http", { toolsets: ["issues"] }))).toEqual({ mcpServers: { clawhammer: { url: "https://git.example.com/mcp?toolsets=issues", headers: { Authorization: "Bearer cwh_pat_abc" } } } });
  expect(JSON.parse(text("cursor", "stdio"))).toEqual({ mcpServers: { clawhammer: { command: "clawhammer", args: ["mcp"], env: { CLAWHAMMER_HOST: "https://git.example.com", CLAWHAMMER_TOKEN: "cwh_pat_abc" } } } });
});

it("Codex snippets", () => {
  expect(text("codex", "http")).toBe('export CLAWHAMMER_TOKEN="cwh_pat_abc"\n---\n[mcp_servers.clawhammer]\nurl = "https://git.example.com/mcp"\nbearer_token_env_var = "CLAWHAMMER_TOKEN"');
  expect(text("codex", "stdio", { readOnly: true })).toBe('[mcp_servers.clawhammer]\ncommand = "clawhammer"\nargs = ["mcp", "--read-only"]\n\n[mcp_servers.clawhammer.env]\nCLAWHAMMER_HOST = "https://git.example.com"\nCLAWHAMMER_TOKEN = "cwh_pat_abc"');
});

it("generic JSON snippets and the placeholder", () => {
  expect(JSON.parse(text("generic", "http"))).toEqual({ mcpServers: { clawhammer: { type: "http", url: "https://git.example.com/mcp", headers: { Authorization: "Bearer cwh_pat_abc" } } } });
  expect(text("generic", "stdio", { token: TOKEN_PLACEHOLDER })).toContain("<YOUR_TOKEN>");
});

it("escapes shell metacharacters in the token", () => {
  expect(text("claude-code", "http", { token: 'a"b$c' })).toContain('Bearer a\\"b\\$c');
});

it("lists capabilities from scopes, toolsets and read-only", () => {
  const w = PRESETS.find((p) => p.value === "write")!.scopes;
  expect(capabilities(w, [], false).join("|")).toContain("Start and cancel Runs");
  expect(capabilities(w, [], true).join("|")).not.toContain("Start and cancel Runs");
  expect(capabilities(w, ["issues"], false).join("|")).not.toContain("Pull Request");
  expect(capabilities(["mcp"], [], false)).toEqual([]);
});
