import { useState } from "react";
import { Segmented } from "../components/ui/Segmented";
import { Box } from "../components/Box";
import { CopyField } from "../components/CopyField";
import { ClonePopover } from "./ClonePopover";

/**
 * Empty-Repository page body: HTTP clone instructions with copy buttons for the three ways to
 * get a first commit in (create locally, push an existing clone). `clone` holds the clone URLs
 * (HTTP, and SSH when the server has it enabled); the push commands use the HTTP URL.
 */
export function EmptyRepo({ clone, branch }: { clone: { http: string; ssh?: string }; branch: string }) {
  const [proto, setProto] = useState<"https" | "ssh">("https");
  const url = proto === "ssh" && clone.ssh ? clone.ssh : clone.http;
  const create = `git init -b ${branch}\ngit add .\ngit commit -m "Initial commit"\ngit remote add origin ${url}\ngit push -u origin ${branch}`;
  return (
    <Box title="Quick setup">
      <div style={{ padding: 14, display: "grid", gap: 14 }}>
        {clone.ssh && <Segmented label="Protocol" value={proto} onChange={(v) => setProto(v as "https" | "ssh")} options={[{ value: "https", label: "HTTPS" }, { value: "ssh", label: "SSH" }]} />}
        <div><h5 style={{ margin: "0 0 6px" }}>Clone</h5><ClonePopover clone={clone} /></div>
        <div><h5 style={{ margin: "0 0 6px" }}>Push a new local Repository</h5><CopyField label="Push commands" value={create.replaceAll("\n", " && ")} />
          <pre className="mono" style={{ margin: "8px 0 0", whiteSpace: "pre-wrap" }}>{create}</pre></div>
        <div><h5 style={{ margin: "0 0 6px" }}>Push an existing Repository</h5><CopyField label="Existing push commands" value={`git remote add origin ${url} && git push -u origin ${branch}`} /></div>
      </div>
    </Box>
  );
}
