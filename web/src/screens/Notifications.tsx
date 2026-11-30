import { useCallback, useEffect, useRef, useState } from "react";
import { PageContainer } from "../components/layout/PageContainer";
import { toast } from "../components/toastBus";
import { Button } from "../components/ui/Button";
import { Card } from "../components/ui/Card";
import { Checkbox } from "../components/ui/Checkbox";
import { DropdownMenu } from "../components/ui/DropdownMenu";
import { EmptyState } from "../components/ui/EmptyState";
import { Tabs } from "../components/ui/Tabs";
import { api } from "../lib/api";
import { errorText } from "../lib/errorText";
import { REASON_LABELS, type Notification } from "../lib/notifications";
import { NotificationRow } from "./NotificationRow";

const TABS = [{ id: "unread", label: "Unread" }, { id: "all", label: "All" }, { id: "done", label: "Done" }];

/**
 * `/notifications`: the inbox. Tabs Unread / All / Done, a reason filter (a menu), bulk select with "Mark read"
 * and "Done", "Mark all read", and the keys j/k (move), x (select), r (read) and e (done) on the active row.
 * Rows are one per subject and move to the top when there is new activity.
 */
export function Notifications() {
  const [tab, setTab] = useState("unread");
  const [reason, setReason] = useState("");
  const [items, setItems] = useState<Notification[] | null>(null);
  const [sel, setSel] = useState<Set<string>>(new Set());
  const [cur, setCur] = useState(0);
  const [err, setErr] = useState("");
  const itemsRef = useRef<Notification[]>([]);
  itemsRef.current = items ?? [];
  const query = `state=${tab}${reason ? `&reason=${reason}` : ""}`;
  const load = useCallback(() => api<{ items: Notification[] }>("GET", `/user/notifications?${query}`).then((r) => { setItems(r.items); setSel(new Set()); setCur(0); }, (e) => setErr(errorText(e))), [query]);
  useEffect(() => { void load(); }, [load]);

  const patch = useCallback(async (ids: string[], state: "read" | "done") => {
    try { await Promise.all(ids.map((id) => api("PATCH", `/user/notifications/${id}`, { state }))); await load(); } catch (e) { setErr(errorText(e)); }
  }, [load]);
  const markAll = async () => {
    try { await api("PUT", `/user/notifications?${reason ? `reason=${reason}` : ""}`, { state: "read" }); toast("All marked as read"); await load(); } catch (e) { setErr(errorText(e)); }
  };
  useEffect(() => {
    const on = (e: KeyboardEvent) => {
      const t = e.target as HTMLElement | null;
      if (e.metaKey || e.ctrlKey || e.altKey || t?.tagName === "INPUT" || t?.tagName === "TEXTAREA") return;
      const list = itemsRef.current;
      if (e.key === "j") setCur((c) => Math.min(c + 1, list.length - 1));
      else if (e.key === "k") setCur((c) => Math.max(c - 1, 0));
      else if (e.key === "x" && list[cur]) setSel((s) => { const n = new Set(s); n.has(list[cur].id) ? n.delete(list[cur].id) : n.add(list[cur].id); return n; });
      else if ((e.key === "e" || e.key === "r") && list[cur]) { const ids = sel.size ? [...sel] : [list[cur].id]; void patch(ids, e.key === "e" ? "done" : "read"); }
    };
    window.addEventListener("keydown", on);
    return () => window.removeEventListener("keydown", on);
  }, [cur, sel, patch]);

  const ids = [...sel];
  return (
    <PageContainer size="default">
      <h1 className="mb-4 mt-0 text-xl font-bold tracking-tight">Notifications</h1>
      <Tabs label="Notification state" tabs={TABS} value={tab} onChange={setTab} />
      <div className="my-3 flex items-center gap-2">
        <Checkbox aria-label="Select all" checked={!!items?.length && sel.size === items.length} onChange={(e) => setSel(e.target.checked ? new Set((items ?? []).map((n) => n.id)) : new Set())} />
        {ids.length > 0 ? <>
          <Button variant="outline" size="sm" onClick={() => patch(ids, "read")}>Mark read</Button>
          <Button variant="outline" size="sm" onClick={() => patch(ids, "done")}>Done</Button>
          <span className="text-xs text-muted-foreground">{ids.length} selected</span>
        </> : <Button variant="outline" size="sm" onClick={markAll}>Mark all read</Button>}
        <div className="ml-auto">
          <DropdownMenu label="Filter by reason" triggerClassName="h-7 rounded-md border border-input bg-card px-2.5 text-xs" align="end"
            trigger={<>{reason ? REASON_LABELS[reason] : "All reasons"}</>}
            items={[{ label: "All reasons", checked: reason === "", onSelect: () => setReason("") }, ...Object.entries(REASON_LABELS).map(([k, v]) => ({ label: v, checked: reason === k, onSelect: () => setReason(k) }))]} />
        </div>
      </div>
      {err && <p role="alert" className="text-destructive">{err}</p>}
      <Card>
        {items && items.length === 0 && <EmptyState icon="info" title="You're all caught up" description="Mentions, review requests and Run results are listed here." />}
        {items && items.length > 0 && <ul role="tabpanel" aria-label="Notifications" className="m-0 list-none p-0">
          {items.map((n, i) => <NotificationRow key={n.id} n={n} selected={sel.has(n.id)} active={i === cur} onSelect={(on) => setSel((s) => { const x = new Set(s); on ? x.add(n.id) : x.delete(n.id); return x; })} />)}
        </ul>}
      </Card>
    </PageContainer>
  );
}
