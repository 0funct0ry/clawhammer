import { useRef, useState } from "react";
import { Button } from "../components/Button";
import { BrowseError } from "../components/BrowseError";
import { CommitDialog } from "../components/repo/CommitDialog";
import { toast } from "../components/toastBus";
import { Icon } from "../icons/Icon";
import { encodePath, repoApi, repoBase, type TreeDoc } from "../lib/browse";
import { uploadFiles } from "../lib/lifecycle";
import { useUser } from "../lib/session";
import { useApiGet } from "../lib/useApiGet";
import { RepoHead } from "../parts/RepoHead";
import { useNavigate } from "../router/hooks";

interface Picked { path: string; file: File }

/**
 * `/{owner}/{repo}/upload/{ref}/{dir}`: upload many files in one commit. A Tailwind drop zone (or "choose files") collects files, folder
 * drops keep their relative paths; each row has a Remove button. Uploading opens the same commit dialog as the editor. If some paths already
 * exist the server answers 409 listing them, and the dialog offers to overwrite them.
 */
export function UploadFiles({ owner, repo, rest = "" }: { owner: string; repo: string; rest?: string }) {
  const base = repoBase(owner, repo);
  const where = useApiGet<TreeDoc>(`${repoApi(owner, repo)}/tree/${encodePath(rest)}`);
  const nav = useNavigate();
  const user = useUser();
  const input = useRef<HTMLInputElement>(null);
  const [files, setFiles] = useState<Picked[]>([]);
  const [open, setOpen] = useState(false);
  const [overwrite, setOverwrite] = useState(false);
  const [over, setOver] = useState(false);
  const dir = where.data?.path ?? "";
  const refName = where.data?.ref ?? "";
  const add = (list: FileList | File[]) => setFiles((cur) => {
    const next = [...cur];
    for (const f of Array.from(list)) {
      const rel = (f as File & { webkitRelativePath?: string }).webkitRelativePath || f.name;
      const path = dir ? `${dir}/${rel}` : rel;
      if (!next.some((x) => x.path === path)) next.push({ path, file: f });
    }
    return next;
  });
  return (
    <div className="page">
      <RepoHead owner={owner} repo={repo} tab="code" />
      {where.error && <BrowseError error={where.error} home={base} />}
      {where.data && (
        <div className="mx-auto max-w-2xl">
          <h2 className="mb-2 text-lg">Upload files to {dir || "the root"} <span className="text-[13px] font-normal text-muted-foreground">on {refName}</span></h2>
          <div role="group" aria-label="Drop files here" onDragOver={(e) => { e.preventDefault(); setOver(true); }} onDragLeave={() => setOver(false)}
            onDrop={(e) => { e.preventDefault(); setOver(false); add(e.dataTransfer.files); }}
            className={`grid place-items-center gap-2 rounded-lg border-2 border-dashed p-10 text-center ${over ? "border-primary bg-primary-soft" : "border-border"}`}>
            <Icon name="upload" size={24} />
            <p className="text-[13px] text-muted-foreground">Drag files or folders here, or</p>
            <Button onClick={() => input.current?.click()}>Choose files</Button>
            <input ref={input} type="file" multiple hidden aria-label="Choose files" onChange={(e) => { if (e.target.files) add(e.target.files); e.target.value = ""; }} />
          </div>
          {files.length > 0 && (
            <ul className="mt-3 divide-y divide-border rounded-lg border border-border">
              {files.map((f) => (
                <li key={f.path} className="flex items-center justify-between gap-2 px-3 py-2 text-[13px]">
                  <span className="font-mono">{f.path}</span>
                  <Button aria-label={`Remove ${f.path}`} onClick={() => setFiles((c) => c.filter((x) => x.path !== f.path))}>Remove</Button>
                </li>
              ))}
            </ul>
          )}
          <div className="mt-4 flex gap-2"><Button variant="pri" disabled={files.length === 0} onClick={() => setOpen(true)}>Commit changes…</Button><Button onClick={() => nav(base)}>Cancel</Button></div>
          <CommitDialog open={open} onClose={() => setOpen(false)} branch={refName} suggestedBranch={`${user?.username ?? "user"}-patch-1`} defaultMessage={`Add ${files.length} file${files.length === 1 ? "" : "s"}`}
            confirmLabel={overwrite ? "Overwrite and commit" : "Commit changes"}
            onSubmit={async (f) => {
              try {
                const r = await uploadFiles(owner, repo, files, { ...f, overwrite });
                toast("Uploaded");
                setOpen(false);
                nav(r.new_branch ? `${base}/compare/${encodePath(refName)}...${encodePath(r.branch)}` : `${base}/tree/${encodePath(r.branch)}/${encodePath(dir)}`);
              } catch (e) {
                const msg = e instanceof Error ? e.message : "Could not upload";
                if (/already exist/.test(msg)) setOverwrite(true);
                throw new Error(/already exist/.test(msg) ? `${msg}. Commit again to overwrite them.` : msg);
              }
            }} />
        </div>
      )}
    </div>
  );
}
