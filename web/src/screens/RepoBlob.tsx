import { useEffect, useState } from "react";
import { Box } from "../components/Box";
import { BrowseError } from "../components/BrowseError";
import { Button } from "../components/Button";
import { CodeView } from "../components/CodeView";
import { Kbd } from "../components/Kbd";
import { Markdown } from "../components/Markdown";
import { PathCrumbs } from "../components/PathCrumbs";
import { Tabs } from "../components/Tabs";
import { Icon } from "../icons/Icon";
import { encodePath, humanSize, repoApi, repoBase, type BlobDoc } from "../lib/browse";
import { useApiGet } from "../lib/useApiGet";
import { RepoHead } from "../parts/RepoHead";
import { RepoBlobMock } from "./RepoBlobMock";
import { RepoGate } from "./RepoGate";

/** Parse `#L10` / `#L10-L20` into the inclusive list of highlighted lines. */
export function readRange(hash: string): number[] {
  const m = /^#L(\d+)(?:-L(\d+))?$/.exec(hash);
  if (!m) return [];
  const a = +m[1], z = Math.max(+(m[2] ?? m[1]), a);
  return Array.from({ length: Math.min(z - a + 1, 5000) }, (_, i) => a + i);
}

/**
 * File view (SPEC §8.1): ref button, path crumbs, Blame / Raw / Edit, size and language header, and
 * highlighted source with `#L10-L20` line anchors (click a number, shift-click to extend). Markdown
 * files get a Preview tab; images preview inline; binary and oversized files offer the raw download.
 */
export function RepoBlob({ owner, repo, rest }: { owner: string; repo: string; rest: string }) {
  return (
    <RepoGate owner={owner} repo={repo} mock={<RepoBlobMock owner={owner} repo={repo} path={rest} />}>
      {(d) => <BlobBody owner={owner} repo={repo} rest={rest} visibility={d.repo.visibility} />}
    </RepoGate>
  );
}

function BlobBody({ owner, repo, rest, visibility }: { owner: string; repo: string; rest: string; visibility: string }) {
  const base = repoBase(owner, repo);
  const s = useApiGet<BlobDoc>(`${repoApi(owner, repo)}/blob/${encodePath(rest)}`);
  const [hl, setHl] = useState<number[]>(() => readRange(window.location.hash));
  const [tab, setTab] = useState("preview");
  useEffect(() => { const on = () => setHl(readRange(window.location.hash)); window.addEventListener("hashchange", on); return () => window.removeEventListener("hashchange", on); }, []);
  const doc = s.data;
  useEffect(() => { if (doc && hl[0]) document.getElementById(`L${hl[0]}`)?.scrollIntoView?.({ block: "center" }); }, [doc]); // eslint-disable-line react-hooks/exhaustive-deps
  const select = (n: number, shift: boolean) => {
    const a = shift && hl[0] ? Math.min(hl[0], n) : n, z = shift && hl[0] ? Math.max(hl[hl.length - 1], n) : n;
    const h = a === z ? `#L${a}` : `#L${a}-L${z}`;
    history.replaceState(null, "", window.location.pathname + h);
    setHl(readRange(h));
  };
  const raw = doc ? `/${owner}/${repo}/raw/${doc.ref}/${encodePath(doc.path)}` : "";
  const md = doc?.markdown !== undefined;
  return (
    <div className="page">
      <RepoHead owner={owner} repo={repo} tab="code" visibility={visibility} />
      {s.loading && <p className="sub" role="status">Loading…</p>}
      {s.error && <BrowseError error={s.error} home={base} />}
      {doc && (
        <>
          <div className="row" style={{ marginBottom: 10 }}>
            <Button onClick={() => window.dispatchEvent(new KeyboardEvent("keydown", { key: "w" }))}><Icon name="branch" size={14} />{doc.ref}<Kbd>w</Kbd></Button>
            <PathCrumbs base={base} repo={repo} refName={doc.ref} path={doc.path} />
            <span style={{ flex: 1 }} />
            <a className="btn sm" href={`${base}/blame/${doc.ref}/${encodePath(doc.path)}`}>Blame</a>
            <a className="btn sm" href={raw}>Raw</a>
            <a className="btn sm" href={`${raw}?download=1`}>Download</a>
          </div>
          <Box plain title={<span className="hint">{doc.name}</span>} right={`${doc.kind === "text" ? `${doc.line_count} lines, ` : ""}${humanSize(doc.size)}${doc.lang ? `, ${doc.lang}` : ""}`}>
            {md && <Tabs variant="tabs" active={tab} onSelect={setTab} items={[{ id: "preview", label: "Preview" }, { id: "code", label: "Code" }]} />}
            {doc.kind === "text" && md && tab === "preview" && <Markdown html={doc.markdown} />}
            {doc.kind === "text" && !(md && tab === "preview") && (
              <>
                {doc.plain && <p className="hint" style={{ padding: "8px 12px" }}>Large file: syntax highlighting is off.</p>}
                <CodeView htmlLines={doc.lines ?? []} hl={hl} onLine={select} />
              </>
            )}
            {doc.kind === "image" && <div style={{ padding: 16 }}><img src={raw} alt={doc.name} style={{ maxWidth: "100%" }} /></div>}
            {doc.kind === "binary" && <p className="hint" style={{ padding: 16 }}>Binary file ({humanSize(doc.size)}). <a href={`${raw}?download=1`}>Download it</a>.</p>}
            {doc.kind === "toolarge" && <p className="hint" style={{ padding: 16 }}>This file is too large to display ({humanSize(doc.size)}). <a href={raw}>View raw</a>.</p>}
          </Box>
          {hl.length > 0 && <p className="hint" style={{ marginTop: 8 }}>Lines {hl[0]}{hl.length > 1 ? `–${hl[hl.length - 1]}` : ""} selected.</p>}
        </>
      )}
    </div>
  );
}
