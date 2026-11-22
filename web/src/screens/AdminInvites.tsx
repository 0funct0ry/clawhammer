import { useCallback, useEffect, useState } from "react";
import { Box } from "../components/Box";
import { Button } from "../components/Button";
import { Chip } from "../components/Chip";
import { EmptyState } from "../components/EmptyState";
import { FormError } from "../components/FormError";
import { Table } from "../components/Table";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import { InviteLinkDialog } from "./InviteLinkDialog";

interface Invite { id: string; email?: string; created_at: string; expires_at: string; used_at?: string }

/** Admin › Invites: list invites (open / used / expired), create a new single-use link (shown once) and revoke open ones. */
export function AdminInvites() {
  const [items, setItems] = useState<Invite[] | null>(null);
  const [link, setLink] = useState<string | null>(null);
  const [err, setErr] = useState("");
  const load = useCallback(() => { api<{ items: Invite[] }>("GET", "/admin/invites").then((r) => setItems(r.items)).catch((e) => setErr(errorText(e))); }, []);
  useEffect(load, [load]);
  const create = async () => {
    setErr("");
    try {
      const r = await api<{ url: string; path: string }>("POST", "/admin/invites", {});
      setLink(r.url.startsWith("http") ? r.url : window.location.origin + r.path);
      load();
    } catch (e) { setErr(errorText(e)); }
  };
  const revoke = async (id: string) => { try { await api("DELETE", `/admin/invites/${id}`); load(); } catch (e) { setErr(errorText(e)); } };
  const state = (i: Invite) => i.used_at ? "used" : new Date(i.expires_at) < new Date() ? "expired" : "open";
  return (
    <Box title="Invites" right={<Button variant="pri" sm onClick={create}>Create invite link</Button>}>
      <FormError message={err} />
      {items && items.length === 0 && <EmptyState title="No invites yet" hint="Create an invite link to let someone register while registration is invite-only." />}
      {items && items.length > 0 && <Table rows={items} columns={[
        { key: "c", header: "Created", render: (i) => new Date(i.created_at).toLocaleString() },
        { key: "e", header: "For", render: (i) => i.email || <span className="hint">anyone with the link</span> },
        { key: "s", header: "State", render: (i) => <Chip tone={state(i) === "open" ? "ok" : "ghost"}>{state(i)}</Chip> },
        { key: "a", header: "", render: (i) => state(i) === "open" ? <Button sm onClick={() => revoke(i.id)}>Revoke</Button> : null },
      ]} />}
      <InviteLinkDialog link={link} onClose={() => setLink(null)} />
    </Box>
  );
}
