import { useState } from "react";
import { DiffFiles } from "../components/DiffFiles";
import { PullFileTree } from "../components/PullFileTree";
import { api } from "../lib/api";
import type { CompareDoc } from "../lib/browse";

/**
 * Files tab of a Pull Request: a file tree on the left and the diff on the right with Unified/Split,
 * Ignore whitespace, Viewed checkboxes and `[` / `]` to step between files. Withheld large diffs load
 * one file at a time from GET /pulls/{n}/compare?path=.
 */
export function PullFiles({ url, compare }: { url: string; compare: CompareDoc }) {
  const [ws, setWs] = useState(false);
  return (
    <div style={{ display: "grid", gridTemplateColumns: "minmax(180px, 260px) 1fr", gap: 14, alignItems: "start" }}>
      <div style={{ position: "sticky", top: 8 }}><PullFileTree files={compare.files} /></div>
      <DiffFiles files={compare.files} ignoreWs={ws} onIgnoreWs={setWs}
        loadFile={async (p) => (await api<CompareDoc>("GET", `${url}/compare?path=${encodeURIComponent(p)}${ws ? "&ignore_ws=1" : ""}`)).files.find((f) => f.path === p)} />
    </div>
  );
}
