import { useEffect, useMemo, useState } from "react";
import { Button } from "../components/Button";
import { Input } from "../components/Input";
import { BrowseError } from "../components/BrowseError";
import { CommitDialog } from "../components/repo/CommitDialog";
import { toast } from "../components/toastBus";
import { Alert } from "../components/ui/Alert";
import { CodeEditor } from "../components/ui/CodeEditor";
import { PipelineDiagnostics } from "../components/pipeline/PipelineDiagnostics";
import { PipelineDryRun } from "../components/pipeline/PipelineDryRun";
import { languageFor } from "../components/ui/codeLanguages";
import { encodePath, repoApi, repoBase, type BlobDoc, type TreeDoc } from "../lib/browse";
import { checkCodeowners, loadFile, putFile, type CommitForm, type CommitResult, type FileDoc } from "../lib/lifecycle";
import { isPipelinePath } from "../lib/pipelines";
import { useUser } from "../lib/session";
import { useApiGet } from "../lib/useApiGet";
import { RepoHead } from "../parts/RepoHead";
import { useNavigate } from "../router/hooks";

/**
 * `/{owner}/{repo}/edit/{ref}/{path}` and `/new/{ref}/{dir}`: the web file editor on the lazy CodeEditor. `rest` is `ref/path`; the server
 * resolves which part is the ref. Edit loads the file with its blob SHA and the branch's protection preview (so the commit dialog can disable
 * "commit directly" up front); New takes a path. Committing sends the loaded SHA, so a concurrent change is refused with a 409 and the buffer
 * stays. Committing to a new branch opens the Compare page to start the Pull Request. Binary, oversize and non-branch refs show why they
 * cannot be edited.
 */
export function EditFile({ owner, repo, rest = "", mode }: { owner: string; repo: string; rest?: string; mode: "edit" | "new" }) {
  const base = repoBase(owner, repo);
  const where = useApiGet<BlobDoc | TreeDoc>(`${repoApi(owner, repo)}/${mode === "edit" ? "blob" : "tree"}/${encodePath(rest)}`);
  const ref = where.data?.ref ?? "";
  const path = where.data?.path ?? "";
  return (
    <div className="page">
      <RepoHead owner={owner} repo={repo} tab="code" />
      {where.loading && <p className="sub" role="status">Loading…</p>}
      {where.error && <BrowseError error={where.error} home={base} />}
      {where.data && <Editor key={`${ref}:${path}`} owner={owner} repo={repo} mode={mode} refName={ref} path={path} />}
    </div>
  );
}

function Editor({ owner, repo, mode, refName, path }: { owner: string; repo: string; mode: "edit" | "new"; refName: string; path: string }) {
  const nav = useNavigate();
  const user = useUser();
  const base = repoBase(owner, repo);
  const [doc, setDoc] = useState<FileDoc | null>(null);
  const [loadErr, setLoadErr] = useState("");
  const [started, setStarted] = useState(false);
  const [text, setText] = useState<string | null>(null);
  const [name, setName] = useState(mode === "new" ? (path ? `${path}/` : "") : path);
  const [open, setOpen] = useState(false);
  const [unknown, setUnknown] = useState<string[]>([]);
  const isOwners = /(^|\/)CODEOWNERS$/.test(name.trim());
  useEffect(() => {
    if (!isOwners) { setUnknown([]); return; }
    const id = setTimeout(() => { checkCodeowners(owner, repo, text ?? "").then((r) => setUnknown(r.unknown), () => setUnknown([])); }, 400);
    return () => clearTimeout(id);
  }, [isOwners, text, owner, repo]);
  if (mode === "edit" && !started) {
    setStarted(true);
    loadFile(owner, repo, refName, path).then((d) => { setDoc(d); setText(d.content ?? ""); }).catch((e) => setLoadErr(e instanceof Error ? e.message : "Could not load the file"));
  }
  const suggested = useMemo(() => `${user?.username ?? "user"}-patch-1`, [user]);
  if (mode === "edit" && loadErr) return <Alert variant="destructive">{loadErr}</Alert>;
  if (mode === "edit" && !doc) return <p className="sub" role="status">Loading…</p>;
  if (mode === "edit" && doc && !doc.editable) return <Alert variant="warning" title="This file cannot be edited here">{doc.reason ?? "Use Git to edit it."}</Alert>;
  const value = text ?? "";
  const target = name.trim();
  const submit = async (f: CommitForm) => {
    let r: CommitResult;
    try {
      r = await putFile(owner, repo, target, { ...f, content: value, sha: mode === "edit" ? doc?.sha : undefined, from_path: mode === "edit" && name !== path ? path : undefined });
    } catch (e) { throw new Error(e instanceof Error ? e.message : "Could not commit"); }
    setOpen(false);
    toast("Committed");
    if (r.new_branch) nav(`${base}/compare/${encodePath(refName)}...${encodePath(r.branch)}`);
    else nav(`${base}/blob/${encodePath(r.branch)}/${encodePath(target)}`);
  };
  return (
    <>
      <div className="mb-3 flex flex-wrap items-center gap-2">
        <a href={base} className="font-medium">{repo}</a><span className="text-subtle">/</span>
        <Input aria-label="File path" className="max-w-md font-mono" value={name} onChange={(e) => setName(e.target.value)} placeholder="path/to/file.txt" />
        <span className="text-[13px] text-muted-foreground">in {refName}</span>
        <span className="flex-1" />
        <Button onClick={() => nav(mode === "edit" ? `${base}/blob/${encodePath(refName)}/${encodePath(path)}` : base)}>Cancel changes</Button>
        <Button variant="pri" disabled={!target || (mode === "edit" && value === (doc?.content ?? "") && name === path)} onClick={() => setOpen(true)}>{mode === "new" ? "Commit new file…" : "Commit changes…"}</Button>
      </div>
      {isOwners && <div className="mb-3"><Alert variant={unknown.length ? "warning" : "info"}>{unknown.length ? `Unknown owners: ${unknown.map((u) => `@${u}`).join(", ")}. They are not a user or Team here.` : "CODEOWNERS is checked as you type: unknown owners are flagged before you commit."}</Alert></div>}
      <CodeEditor value={value} onChange={setText} language={languageFor(target || "file.txt")} fileName={target || "untitled"} height={560} label="File contents"
        actions={isPipelinePath(target) && mode === "edit" ? <PipelineDryRun owner={owner} repo={repo} path={target} branch={refName} /> : undefined} />
      {isPipelinePath(target) && <PipelineDiagnostics path={target} content={value} />}
      <CommitDialog open={open} onClose={() => setOpen(false)} branch={refName} suggestedBranch={suggested} preview={doc?.preview}
        defaultMessage={mode === "new" ? `Create ${target}` : `Update ${path.split("/").pop()}`} confirmLabel={mode === "new" ? "Commit new file" : "Commit changes"} onSubmit={submit} />
    </>
  );
}
