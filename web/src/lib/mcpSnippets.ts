/** Client config snippets for the embedded MCP server (M19, D13). Pure functions: golden-tested per client and transport. */

export type AgentClient = "claude-code" | "codex" | "cursor" | "generic";
export type AgentTransport = "http" | "stdio";
export type AgentPreset = "read" | "write" | "custom";

export const CLIENTS: { value: AgentClient; label: string }[] = [
  { value: "claude-code", label: "Claude Code" }, { value: "codex", label: "Codex" }, { value: "cursor", label: "Cursor" }, { value: "generic", label: "Generic JSON" },
];

export const PRESETS: { value: AgentPreset; label: string; scopes: string[] }[] = [
  { value: "read", label: "Read-only", scopes: ["mcp", "repo:read"] },
  { value: "write", label: "Read & write", scopes: ["mcp", "repo:read", "repo:write", "issues:write", "pipelines:write"] },
  { value: "custom", label: "Custom", scopes: ["mcp", "repo:read"] },
];

export const TOOLSETS = ["identity", "repos", "issues", "pulls", "cicd", "releases"] as const;

/** Placeholder used when the snippet is generated for an existing token: the UI never reads token values back. */
export const TOKEN_PLACEHOLDER = "<YOUR_TOKEN>";

export interface SnippetInput {
  client: AgentClient;
  transport: AgentTransport;
  /** Server origin, e.g. https://git.example.com (no trailing slash needed). */
  serverUrl: string;
  /** MCP endpoint path from /meta, default /mcp. */
  path?: string;
  token: string;
  toolsets?: string[];
  readOnly?: boolean;
}

/** One copyable block of a snippet. */
export interface SnippetPart { title: string; language: "bash" | "json" | "toml"; text: string }

const trim = (s: string) => s.replace(/\/+$/, "");

/** The HTTP endpoint with the narrowing query (`toolsets`, `readonly`). */
export function endpoint({ serverUrl, path = "/mcp", toolsets = [], readOnly }: Pick<SnippetInput, "serverUrl" | "path" | "toolsets" | "readOnly">): string {
  const q: string[] = [];
  if (toolsets.length) q.push(`toolsets=${toolsets.join(",")}`);
  if (readOnly) q.push("readonly=1");
  return trim(serverUrl) + path + (q.length ? `?${q.join("&")}` : "");
}

/** Arguments of `clawhammer mcp` for the chosen narrowing. */
export function stdioArgs({ toolsets = [], readOnly }: Pick<SnippetInput, "toolsets" | "readOnly">): string[] {
  const a = ["mcp"];
  if (toolsets.length) a.push("--toolsets", toolsets.join(","));
  if (readOnly) a.push("--read-only");
  return a;
}

const json = (v: unknown) => JSON.stringify(v, null, 2);
const shq = (s: string) => `"${s.replace(/(["\\$`])/g, "\\$1")}"`;
const tq = (s: string) => JSON.stringify(s);

/** Builds the snippet parts for a client and transport. */
export function buildSnippet(i: SnippetInput): SnippetPart[] {
  const url = endpoint(i);
  const env = { CLAWHAMMER_HOST: trim(i.serverUrl), CLAWHAMMER_TOKEN: i.token };
  const args = stdioArgs(i);
  const header = { Authorization: `Bearer ${i.token}` };
  switch (i.client) {
    case "claude-code":
      return i.transport === "http"
        ? [{ title: "Run once in your terminal", language: "bash", text: `claude mcp add --transport http clawhammer ${shq(url)} --header ${shq(`Authorization: Bearer ${i.token}`)}` }]
        : [{ title: "Run once in your terminal", language: "bash", text: `claude mcp add clawhammer -e CLAWHAMMER_HOST=${shq(env.CLAWHAMMER_HOST)} -e CLAWHAMMER_TOKEN=${shq(i.token)} -- clawhammer ${args.join(" ")}` }];
    case "cursor":
      return [{ title: "~/.cursor/mcp.json", language: "json", text: json({ mcpServers: { clawhammer: i.transport === "http" ? { url, headers: header } : { command: "clawhammer", args, env } } }) }];
    case "codex":
      return i.transport === "http"
        ? [
          { title: "Shell profile", language: "bash", text: `export CLAWHAMMER_TOKEN=${shq(i.token)}` },
          { title: "~/.codex/config.toml", language: "toml", text: `[mcp_servers.clawhammer]\nurl = ${tq(url)}\nbearer_token_env_var = "CLAWHAMMER_TOKEN"` },
        ]
        : [{ title: "~/.codex/config.toml", language: "toml", text: `[mcp_servers.clawhammer]\ncommand = "clawhammer"\nargs = [${args.map(tq).join(", ")}]\n\n[mcp_servers.clawhammer.env]\nCLAWHAMMER_HOST = ${tq(env.CLAWHAMMER_HOST)}\nCLAWHAMMER_TOKEN = ${tq(i.token)}` }];
    default:
      return [{ title: "MCP client configuration", language: "json", text: json({ mcpServers: { clawhammer: i.transport === "http" ? { type: "http", url, headers: header } : { command: "clawhammer", args, env } } }) }];
  }
}

/** What an agent can do with the chosen scopes and toolsets (shown beside the snippet). */
export function capabilities(scopes: string[], toolsets: string[], readOnly: boolean): string[] {
  const has = (s: string) => scopes.includes(s);
  const on = (g: string) => toolsets.length === 0 || toolsets.includes(g);
  const out: string[] = [];
  if (has("repo:read")) {
    if (on("repos")) out.push("Browse Repositories, read files, search code, read commits");
    if (on("issues")) out.push("Read Issues");
    if (on("pulls")) out.push("Read Pull Requests and their diffs");
    if (on("cicd")) out.push("Read Runs, failures and logs");
    if (on("releases")) out.push("Read Releases");
  }
  if (!readOnly) {
    if (has("issues:write") || has("repo:write")) {
      if (on("issues")) out.push("Create and comment on Issues");
      if (on("pulls")) out.push("Open, review and merge Pull Requests (merge needs the head SHA and passing checks)");
    }
    if ((has("pipelines:write") || has("repo:write")) && on("cicd")) out.push("Start and cancel Runs");
  }
  return out;
}
