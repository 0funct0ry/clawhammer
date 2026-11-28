import { useEffect, useState } from "react";
import { deleteFile, loadFile, type FileDoc } from "../../lib/lifecycle";
import { useUser } from "../../lib/session";
import { toast } from "../toastBus";
import { CommitDialog } from "./CommitDialog";

/**
 * Delete-file dialog of the blob view: the same commit dialog as the editor (direct commit or new branch + Pull Request, sign-off), titled
 * "Delete {file}". It loads the file's blob SHA and protection preview when opened, sends the SHA so a concurrent change is refused, and
 * calls `onDone(branch, newBranch)` after the commit.
 */
export function DeleteFileDialog({ open, onClose, owner, repo, refName, path, onDone }: {
  open: boolean; onClose: () => void; owner: string; repo: string; refName: string; path: string; onDone: (branch: string, newBranch: boolean) => void;
}) {
  const user = useUser();
  const [doc, setDoc] = useState<FileDoc | null>(null);
  useEffect(() => { if (open) loadFile(owner, repo, refName, path).then(setDoc).catch(() => setDoc(null)); }, [open, owner, repo, refName, path]);
  return (
    <CommitDialog open={open} title={`Delete ${path.split("/").pop()}`} confirmLabel="Delete file" onClose={onClose} branch={refName}
      suggestedBranch={`${user?.username ?? "user"}-patch-1`} preview={doc?.preview} defaultMessage={`Delete ${path.split("/").pop()}`}
      onSubmit={async (f) => {
        const r = await deleteFile(owner, repo, path, { ...f, sha: doc?.sha }).catch((e) => { throw new Error(e instanceof Error ? e.message : "Could not delete"); });
        toast("File deleted");
        onClose();
        onDone(r.branch, r.new_branch);
      }} />
  );
}
