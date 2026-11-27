import { useCallback, useEffect, useState } from "react";
import { Box } from "../components/Box";
import { Button } from "../components/Button";
import { Chip } from "../components/Chip";
import { FormError } from "../components/FormError";
import { Table } from "../components/Table";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import { useClientTable } from "../lib/useClientTable";
import { useUser, type User } from "../lib/session";
import { AdminPager, AdminToolbar } from "./AdminToolbar";

type Row = User & { disabled_at?: string };

/** Admin › Users: every account with role and status in a searchable, sortable, paginated table; promote to site admin, disable or re-enable. Backed by /admin/users. */
export function AdminUsers() {
  const me = useUser();
  const [users, setUsers] = useState<Row[] | null>(null);
  const t = useClientTable<Row>(users ?? [], (u) => `${u.username} ${u.display_name} ${u.email}`, { name: (a, b) => a.username.localeCompare(b.username), newest: (a, b) => b.created_at.localeCompare(a.created_at), admins: (a, b) => Number(b.is_site_admin) - Number(a.is_site_admin) });
  const [err, setErr] = useState("");
  const load = useCallback(() => { api<{ items: User[] }>("GET", "/admin/users").then((r) => setUsers(r.items)).catch((e) => setErr(errorText(e))); }, []);
  useEffect(load, [load]);
  const act = async (u: string, what: "promote" | "disable" | "enable") => {
    setErr("");
    try { await api("POST", `/admin/users/${u}/${what}`); load(); } catch (e) { setErr(errorText(e)); }
  };
  return (
    <Box title="Users" right={users?.length}>
      <AdminToolbar label="Search users" q={t.q} onQ={t.setQ} sort={t.sort} onSort={t.setSort} sorts={[{ value: "name", label: "Username" }, { value: "newest", label: "Newest" }, { value: "admins", label: "Admins first" }]} />
      <FormError message={err} />
      {users && <Table rows={t.rows} columns={[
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
      <AdminPager page={t.page} pageCount={t.pageCount} onChange={t.setPage} />
    </Box>
  );
}
