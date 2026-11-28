import { useEffect, useState } from "react";
import { useUser } from "../lib/session";
import { useNavigate } from "../router/hooks";
import { Box } from "../components/Box";
import { BrowseError } from "../components/BrowseError";
import { CodeView } from "../components/CodeView";
import { Markdown } from "../components/Markdown";
import { Tabs } from "../components/Tabs";
import { FileCommitCard } from "../components/repo/FileCommitCard";
import { DeleteFileDialog } from "../components/repo/DeleteFileDialog";
import { FileToolbar } from "../components/repo/FileToolbar";
import { encodePath, humanSize, repoApi, repoBase, type BlobDoc } from "../lib/browse";
import { useApiGet } from "../lib/useApiGet";
import { RepoHead } from "../parts/RepoHead";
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
    <RepoGate owner={owner} repo={repo}>
      {(d) => <BlobBody owner={owner} repo={repo} rest={rest} visibility={d.repo.visibility} archived={d.repo.is_archived} />}
    </RepoGate>
  );
}

function BlobBody({ owner, repo, rest, visibility, archived }: { owner: string; repo: string; rest: string; visibility: string; archived: boolean }) {
  const user = useUser();
  const nav = useNavigate();
  const [del, setDel] = useState(false);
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
          <FileToolbar base={base} repo={repo} refName={doc.ref} sha={doc.commit ?? doc.ref} path={doc.path} mode="code" raw={raw} editable={!!user && !archived && !/^[0-9a-f]{40}$/.test(doc.ref)} onDelete={() => setDel(true)} />
          <DeleteFileDialog open={del} onClose={() => setDel(false)} owner={owner} repo={repo} refName={doc.ref} path={doc.path} onDone={(b, nb) => nav(nb ? `${base}/compare/${doc.ref}...${b}` : `${base}/tree/${doc.ref}`)} />
          <FileCommitCard owner={owner} repo={repo} base={base} commit={doc.commit ?? doc.ref} path={doc.path} />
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
