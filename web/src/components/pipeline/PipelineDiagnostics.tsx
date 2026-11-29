import { useEffect, useState } from "react";
import { validateFiles, type Diag } from "../../lib/pipelines";
import { PipelineErrors } from "./PipelineErrors";

/**
 * Live diagnostics for a Pipeline file being edited: 400 ms after the last keystroke it posts the text to
 * `POST /pipelines/validate` and shows the findings (code, message, hint, line:col) in a panel under the editor.
 * Reports `onResult` so the screen can warn before committing an invalid file. Network failures are silent: the commit is still possible.
 */
export function PipelineDiagnostics({ path, content, onResult }: { path: string; content: string; onResult?: (errors: Diag[]) => void }) {
  const [res, setRes] = useState<{ errors: Diag[]; warnings: Diag[] } | null>(null);
  useEffect(() => {
    let live = true;
    const id = setTimeout(() => {
      validateFiles([{ path, content }]).then((r) => {
        if (!live) return;
        const f = r.files[0];
        setRes({ errors: f.errors, warnings: f.warnings });
        onResult?.(f.errors);
      }, () => { if (live) setRes(null); });
    }, 400);
    return () => { live = false; clearTimeout(id); };
  }, [path, content]); // eslint-disable-line react-hooks/exhaustive-deps
  if (!res) return null;
  if (res.errors.length === 0 && res.warnings.length === 0) return <p role="status" className="mt-2 text-[13px] text-success">✓ Pipeline is valid</p>;
  return <div className="mt-2"><PipelineErrors errors={res.errors} warnings={res.warnings} /></div>;
}
