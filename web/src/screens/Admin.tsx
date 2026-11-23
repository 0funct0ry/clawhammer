import { EmptyState } from "../components/EmptyState";
import { Tabs } from "../components/Tabs";
import { AdminInvites } from "./AdminInvites";
import { AdminUsers } from "./AdminUsers";

const SECTIONS = ["overview", "users", "invites", "organizations", "runners", "mirrors", "tasks", "storage", "settings"];

/** Site administration: Users and Invites are real; the other §19.3 sections show the mockup's admin stub until their back ends exist. */
export function Admin({ section = "overview" }: { section?: string }) {
  const sec = SECTIONS.includes(section) ? section : "overview";
  return (
    <div className="page">
      <h1 className="h1">Site administration</h1>
      <Tabs items={SECTIONS.map((s) => ({ id: s, label: s[0].toUpperCase() + s.slice(1), to: s === "overview" ? "/admin" : `/admin/${s}` }))} active={sec} />
      {sec === "users" && <AdminUsers />}
      {sec === "invites" && <AdminInvites />}
      {sec !== "users" && sec !== "invites" && <EmptyState title="Nothing to show yet" hint="This section lists instance-wide records with search, sort and pagination." />}
    </div>
  );
}
