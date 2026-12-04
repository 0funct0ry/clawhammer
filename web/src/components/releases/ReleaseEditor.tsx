import { useEffect, useRef, useState } from "react";
import { api } from "../../lib/api";
import { repoBase } from "../../lib/browse";
import { errorText } from "../../lib/errorText";
import { releasesApi, tagApi, tagWeb, type ReleaseJson } from "../../lib/releases";
import { uploadAsset, type UploadHandle } from "../../lib/releaseUpload";
import { useNavigate } from "../../router/hooks";
import { MarkdownEditor } from "../MarkdownEditor";
import { RefSelect } from "../repo/RefSelect";
import { Button } from "../ui/Button";
import { Checkbox } from "../ui/Checkbox";
import { Dialog } from "../ui/Dialog";
import { Field } from "../ui/Field";
import { Input } from "../ui/Input";
import { AssetDropZone, type QueuedFile } from "./AssetDropZone";
import { GenerateNotesDialog } from "./GenerateNotesDialog";

/**
 * The Release form for `/releases/new` and `/releases/edit/*` (`release` set = editing). Tag input with a hint whether the
 * tag exists or will be created on publish, target ref picker, title, Markdown notes with "Generate release notes", the
 * asset drop zone with per-file progress and cancel, pre-release and "Set as the latest release" boxes, and Save draft /
 * Publish buttons. Dropping a file first saves the draft (a draft never creates its tag). Leaving with unsaved changes
 * asks in a dialog.
 */
export function ReleaseEditor({ owner, repo, release, initialTag = "", branches, tags, defaultBranch }: { owner: string; repo: string; release?: ReleaseJson; initialTag?: string; branches: string[]; tags: string[]; defaultBranch: string }) {
  const go = useNavigate();
  const base = repoBase(owner, repo);
  const [saved, setSaved] = useState<ReleaseJson | undefined>(release);
  const [tag, setTag] = useState(release?.tag ?? initialTag);
  const [target, setTarget] = useState(release?.target_ref || defaultBranch);
  const [title, setTitle] = useState(release?.title ?? "");
  const [notes, setNotes] = useState(release?.notes ?? "");
  const [pre, setPre] = useState(release?.prerelease ?? false);
  const [latest, setLatest] = useState(release?.latest_mode === "pin");
  const [queue, setQueue] = useState<QueuedFile[]>([]);
  const [err, setErr] = useState("");
  const [busy, setBusy] = useState(false);
  const [dirty, setDirty] = useState(false);
  const [leaving, setLeaving] = useState(false);
  const [gen, setGen] = useState(false);
  const [overwrite, setOverwrite] = useState<File | null>(null);
  const handles = useRef(new Map<number, UploadHandle>());
  const nextId = useRef(1);
  const touch = <T,>(set: (v: T) => void) => (v: T) => { set(v); setDirty(true); };
  useEffect(() => {
    if (!dirty) return;
    const on = (e: BeforeUnloadEvent) => { e.preventDefault(); };
    window.addEventListener("beforeunload", on);
    return () => window.removeEventListener("beforeunload", on);
  }, [dirty]);

  const exists = tags.includes(tag);
  const body = (draft: boolean) => ({ tag_name: tag, target, title, notes, draft, prerelease: pre, make_latest: latest ? "pin" : "auto" });
  const save = async (draft: boolean): Promise<ReleaseJson> => {
    const r = saved
      ? await api<ReleaseJson>("PATCH", `${releasesApi(owner, repo)}/${tagApi(saved.tag)}`, { ...body(draft), tag_name: tag === saved.tag ? undefined : tag })
      : await api<ReleaseJson>("POST", releasesApi(owner, repo), body(draft));
    setSaved(r); setDirty(false);
    return r;
  };
  const submit = async (draft: boolean) => {
    setBusy(true); setErr("");
    try { const r = await save(draft); go(`${base}/releases/tag/${tagWeb(r.tag)}`); }
    catch (e) { setErr(errorText(e)); } finally { setBusy(false); }
  };

  const upload = async (files: File[], replace = false) => {
    if (!tag.trim()) { setErr("Enter a tag before adding files."); return; }
    let r = saved;
    try { r = r ?? await save(true); } catch (e) { setErr(errorText(e)); return; }
    for (const file of files) {
      if (!replace && r.assets.some((a) => a.name === file.name)) { setOverwrite(file); continue; }
      const id = nextId.current++;
      setQueue((q) => [...q, { id, file, progress: 0, state: "uploading" }]);
      const h = uploadAsset(owner, repo, r.tag, file, { replace, onProgress: (f) => setQueue((q) => q.map((x) => x.id === id ? { ...x, progress: f } : x)) });
      handles.current.set(id, h);
      h.done.then((a) => { setQueue((q) => q.map((x) => x.id === id ? { ...x, state: "done", progress: 1 } : x)); setSaved((s) => s && { ...s, assets: [...s.assets.filter((x) => x.name !== a.name), a] }); })
        .catch((e: Error) => setQueue((q) => q.map((x) => x.id === id ? { ...x, state: "error", error: e.message } : x)))
        .finally(() => handles.current.delete(id));
    }
  };
  const leave = () => (dirty ? setLeaving(true) : go(`${base}/releases`));
  const wasPublished = saved ? !saved.draft : false;

  return (
    <form onSubmit={(e) => { e.preventDefault(); void submit(false); }} className="flex flex-col gap-4">
      <Field label="Tag" help={tag ? (exists ? `Uses the existing tag ${tag}.` : `${tag} will be created on ${target} when you publish.`) : "Choose or type a tag."} error={saved && !saved.draft && tag !== saved.tag ? "A published Release's tag cannot change." : undefined}>
        <Input value={tag} list="release-tags" onChange={(e) => touch(setTag)(e.target.value)} disabled={wasPublished} placeholder="v1.0.0" />
      </Field>
      <datalist id="release-tags">{tags.map((t) => <option key={t} value={t} />)}</datalist>
      {!exists && <RefSelect label="Target" value={target} names={branches} onChange={touch(setTarget)} />}
      <Field label="Title"><Input value={title} onChange={(e) => touch(setTitle)(e.target.value)} /></Field>
      <div>
        <div className="mb-1 flex items-center"><span className="flex-1 text-xs font-semibold">Release notes</span>
          <Button size="sm" variant="outline" type="button" onClick={() => setGen(true)}>Generate release notes</Button></div>
        <MarkdownEditor label="Release notes" value={notes} onChange={touch(setNotes)} owner={owner} repo={repo} rows={10} />
      </div>
      <div>
        <span className="mb-1 block text-xs font-semibold">Assets</span>
        <AssetDropZone queue={queue} disabled={busy} onFiles={(f) => void upload(f)} onCancel={(id) => handles.current.get(id)?.cancel()} />
        {saved && saved.assets.length > 0 && <ul aria-label="Attached assets" className="m-0 mt-2 list-none p-0 text-[13px]">{saved.assets.map((a) => <li key={a.name} className="font-mono">{a.name}</li>)}</ul>}
      </div>
      <Checkbox label="Set as a pre-release" checked={pre} onChange={(e) => touch(setPre)(e.target.checked)} />
      <Checkbox label="Set as the latest release" checked={latest} disabled={pre} onChange={(e) => touch(setLatest)(e.target.checked)} />
      {err && <p role="alert" className="m-0 text-[13px] text-destructive">{err}</p>}
      <div className="flex gap-2">
        <Button type="submit" loading={busy} disabled={!tag.trim()}>{wasPublished ? "Update release" : "Publish release"}</Button>
        {!wasPublished && <Button type="button" variant="outline" disabled={busy || !tag.trim()} onClick={() => void submit(true)}>Save draft</Button>}
        <Button type="button" variant="ghost" onClick={leave}>Cancel</Button>
      </div>
      <GenerateNotesDialog owner={owner} repo={repo} tag={tag} target={target} open={gen} onClose={() => setGen(false)} onGenerated={(b, t) => { setNotes(b); if (!title) setTitle(t); setDirty(true); setGen(false); }} />
      <Dialog open={leaving} title="Discard your changes?" description="This Release has unsaved changes." onClose={() => setLeaving(false)}
        footer={<><Button variant="outline" onClick={() => setLeaving(false)}>Keep editing</Button><Button variant="destructive" onClick={() => { setDirty(false); go(`${base}/releases`); }}>Discard</Button></>} />
      <Dialog open={overwrite !== null} title={`Replace ${overwrite?.name}?`} description="An asset with this name is already attached." onClose={() => setOverwrite(null)}
        footer={<><Button variant="outline" onClick={() => setOverwrite(null)}>Keep existing</Button><Button onClick={() => { const f = overwrite; setOverwrite(null); if (f) void upload([f], true); }}>Replace</Button></>} />
    </form>
  );
}
