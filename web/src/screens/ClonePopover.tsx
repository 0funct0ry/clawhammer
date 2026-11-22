import { useState } from "react";
import { CopyField } from "../components/CopyField";
import { Tabs } from "../components/Tabs";
import { useMeta } from "../lib/useFetch";

/**
 * Clone panel with HTTP and SSH tabs. `clone` carries the URLs from the API; the SSH tab only
 * exists when the server has SSH enabled and shows the host key fingerprint (from /meta) so a
 * first connection can be verified. The HTTP tab reminds that the password is a Personal
 * Access Token; the SSH tab points at Settings › SSH keys.
 */
export function ClonePopover({ clone }: { clone: { http: string; ssh?: string } }) {
  const [tab, setTab] = useState<"http" | "ssh">("http");
  const meta = useMeta().data?.ssh;
  const items = [{ id: "http", label: "HTTP" }, ...(clone.ssh ? [{ id: "ssh", label: "SSH" }] : [])];
  return (
    <div style={{ display: "grid", gap: 8 }}>
      <Tabs variant="tabs" items={items} active={tab === "ssh" && clone.ssh ? "ssh" : "http"} onSelect={(id) => setTab(id as "http" | "ssh")} />
      {tab === "ssh" && clone.ssh ? (
        <>
          <CopyField label="SSH clone URL" value={clone.ssh} />
          <p className="hint">Add your public key under <a href="/settings/keys">Settings › SSH keys</a> first.
            {meta && <> Host key fingerprint: <code data-testid="host-fp">{meta.host_key_fingerprint}</code> ({meta.host_key_type}).</>}</p>
        </>
      ) : (
        <>
          <CopyField label="HTTP clone URL" value={clone.http} />
          <p className="hint">When Git asks for a password, use a <a href="/settings/tokens">Personal Access Token</a>.</p>
        </>
      )}
    </div>
  );
}
