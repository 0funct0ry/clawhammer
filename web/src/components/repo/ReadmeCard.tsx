import { useEffect, useState } from "react";
import { api } from "../../lib/api";
import { encodePath, repoApi, type BlobDoc, type Readme } from "../../lib/browse";
import { Markdown } from "../Markdown";
import { Card } from "../ui/Card";
import { Tabs } from "../ui/Tabs";

/**
 * README card with README / LICENSE / AGENTS.md tabs. The README arrives with the tree; LICENSE and AGENTS.md (offered only when the
 * root listing has them, AGENTS.md only with agent features on) are fetched from the blob API when their tab opens.
 */
export function ReadmeCard({ owner, repo, refName, readme, files }: { owner: string; repo: string; refName: string; readme: Readme; files: string[] }) {
  const has = (n: string) => files.some((f) => f.toLowerCase() === n.toLowerCase());
  const tabs = [{ id: "readme", label: "README" }, ...(has("LICENSE") || has("LICENSE.md") ? [{ id: "license", label: "LICENSE" }] : []), ...(has("AGENTS.md") ? [{ id: "agents", label: "AGENTS.md" }] : [])];
  const [tab, setTab] = useState("readme");
  const [doc, setDoc] = useState<BlobDoc | null>(null);
  const path = tab === "license" ? files.find((f) => f.toLowerCase().startsWith("license")) : tab === "agents" ? "AGENTS.md" : undefined;
  useEffect(() => {
    setDoc(null);
    if (!path) return;
    let live = true;
    api<BlobDoc>("GET", `${repoApi(owner, repo)}/blob/${encodePath(refName)}/${encodePath(path)}`).then((d) => live && setDoc(d)).catch(() => {});
    return () => { live = false; };
  }, [owner, repo, refName, path]);
  return (
    <Card className="mt-4">
      {tabs.length > 1 ? <div className="px-3 pt-1"><Tabs label="Repository documents" value={tab} onChange={setTab} tabs={tabs} /></div> : <h3 className="m-0 border-b border-border px-4 py-2.5 text-sm font-semibold">{readme.path}</h3>}
      <div role="tabpanel" aria-labelledby={`tab-${tab}`} className="p-4">
        {tab === "readme" && <Markdown html={readme.html} />}
        {tab !== "readme" && !doc && <p className="m-0 text-muted-foreground" role="status">Loading…</p>}
        {tab !== "readme" && doc?.markdown && <Markdown html={doc.markdown} />}
        {tab !== "readme" && doc && !doc.markdown && <pre className="m-0 overflow-auto whitespace-pre-wrap text-xs">{(doc.lines ?? []).join("\n")}</pre>}
      </div>
    </Card>
  );
}
