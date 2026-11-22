import { useCallback, useEffect, useState } from "react";
import { Box } from "../components/Box";
import { Button } from "../components/Button";
import { Chip } from "../components/Chip";
import { FormError } from "../components/FormError";
import { Table } from "../components/Table";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import { useUser, type User } from "../lib/session";

/** Admin › Users: every account with role and status; promote to site admin, disable or re-enable. Backed by /admin/users. */
export function AdminUsers() {
  const me = useUser();
  const [users, setUsers] = useState<User[] & { disabled_at?: string }[] | null>(null);
  const [err, setErr] = useState("");
  const load = useCallback(() => { api<{ items: User[] }>("GET", "/admin/users").then((r) => setUsers(r.items)).catch((e) => setErr(errorText(e))); }, []);
  useEffect(load, [load]);
  const act = async (u: string, what: "promote" | "disable" | "enable") => {
    setErr("");
    try { await api("POST", `/admin/users/${u}/${what}`); load(); } catch (e) { setErr(errorText(e)); }
  };
  return (
    <Box title="Users" right={users?.length}>
      <FormError message={err} />
      {users && <Table rows={users as (User & { disabled_at?: string })[]} columns={[
        { key: "n", header: "User", render: (u) => <><b>{u.display_name}</b> <span className="hint">@{u.username}</span></> },
        { key: "e", header: "Email", render: (u) => u.email },
        { key: "r", header: "Role", render: (u) => <Chip tone={u.is_site_admin ? "blue" : "ghost"}>{u.is_site_admin ? "site admin" : "member"}</Chip> },
        { key: "s", header: "Status", render: (u) => u.disabled_at ? <Chip tone="err">disabled</Chip> : <Chip tone="ok">active</Chip> },
        { key: "a", header: "", render: (u) => u.username === me?.username ? null : (
          <span className="row" style={{ gap: 6 }}>
            {!u.is_site_admin && <Button sm onClick={() => act(u.username, "promote")}>Make admin</Button>}
            {u.disabled_at ? <Button sm onClick={() => act(u.username, "enable")}>Enable</Button> : <Button sm onClick={() => act(u.username, "disable")}>Disable</Button>}
          </span>) },
      ]} />}
    </Box>
  );
}
