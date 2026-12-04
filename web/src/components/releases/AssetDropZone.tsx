import { useRef, useState } from "react";
import { Icon } from "../../icons/Icon";
import { formatBytes } from "../../lib/artifacts";
import { assetNameError } from "../../lib/releases";
import { Button } from "../ui/Button";
import { Progress } from "../ui/Progress";

export interface QueuedFile { id: number; file: File; progress: number; state: "waiting" | "uploading" | "done" | "error"; error?: string }

/**
 * Drop zone and file picker for Release assets, plus the upload queue: each file shows a progress bar, a Cancel button
 * while uploading and its error otherwise. The parent owns the queue and starts the uploads (`onFiles`); this
 * component only collects files, rejects invalid names, and renders state. `disabled` greys it out (no Release yet).
 */
export function AssetDropZone({ queue, onFiles, onCancel, disabled }: { queue: QueuedFile[]; onFiles: (files: File[]) => void; onCancel: (id: number) => void; disabled?: boolean }) {
  const input = useRef<HTMLInputElement>(null);
  const [over, setOver] = useState(false);
  const [bad, setBad] = useState("");
  const take = (list: FileList | null) => {
    const files = Array.from(list ?? []);
    const err = files.map((f) => assetNameError(f.name) && `${f.name}: ${assetNameError(f.name)}`).find(Boolean);
    setBad(err || "");
    onFiles(files.filter((f) => !assetNameError(f.name)));
  };
  return (
    <div>
      <div onDragOver={(e) => { e.preventDefault(); !disabled && setOver(true); }} onDragLeave={() => setOver(false)}
        onDrop={(e) => { e.preventDefault(); setOver(false); !disabled && take(e.dataTransfer.files); }}
        className={`flex flex-col items-center gap-2 rounded-md border border-dashed p-6 text-[13px] text-muted-foreground ${over ? "border-primary bg-primary-soft" : "border-border"}`}>
        <Icon name="upload" size={18} />
        <span>Drop files here, or</span>
        <Button size="sm" variant="outline" disabled={disabled} onClick={() => input.current?.click()}>Choose files</Button>
        <input ref={input} type="file" multiple hidden aria-label="Choose asset files" onChange={(e) => { take(e.target.files); e.target.value = ""; }} />
      </div>
      {bad && <p role="alert" className="m-0 mt-2 text-[13px] text-destructive">{bad}</p>}
      <ul aria-label="Uploads" className="m-0 mt-3 list-none p-0">
        {queue.map((q) => (
          <li key={q.id} className="mb-2 text-[13px]">
            <div className="flex items-center gap-2">
              <span className="flex-1 font-mono">{q.file.name}</span><span className="text-muted-foreground">{formatBytes(q.file.size)}</span>
              {q.state === "uploading" && <Button size="xs" variant="outline" onClick={() => onCancel(q.id)}>Cancel</Button>}
              {q.state === "done" && <Icon name="check" size={14} />}
            </div>
            {(q.state === "uploading" || q.state === "waiting") && <Progress value={q.progress * 100} label={`Uploading ${q.file.name}`} className="mt-1" />}
            {q.state === "error" && <p role="alert" className="m-0 text-destructive">{q.error}</p>}
          </li>
        ))}
      </ul>
    </div>
  );
}
