import { Box } from "../components/Box";
import { Chip } from "../components/Chip";
import { Gauge } from "../components/Gauge";
import { AdminMirrors } from "./AdminMirrors";
import { AdminRunners } from "./AdminRunners";
import { Tabs } from "../components/Tabs";
import { Table } from "../components/Table";
import { P, REPOS } from "../mock/data";

const SECTIONS = ["overview", "users", "organizations", "runners", "mirrors", "tasks", "storage", "settings"];

/** Site administration (mockup `V.admin`): resource cards against the 1 vCPU / 1 GB budget, Runners and Mirrors; extra tabs for the other §19.3 admin routes. */
export function Admin({ section = "overview" }: { section?: string }) {
  const sec = SECTIONS.includes(section) ? section : "overview";
  const users = Object.entries(P).filter(([, p]) => !("agent" in p));
  return (
    <div className="page">
      <h1 className="h1">Site administration</h1>
      <p className="sub">forge.northwind.dev, clawhammer 1.0.0, SQLite, 1 vCPU, 1 GB</p>
      <Tabs items={SECTIONS.map((s) => ({ id: s, label: s[0].toUpperCase() + s.slice(1), to: s === "overview" ? "/admin" : `/admin/${s}` }))} active={sec} />
      {sec === "overview" && <>
        <div className="grid3">{([["Memory (RSS)", "212 MB", "of 350 MB budget", 61], ["Disk", "9.4 GB", "repos 6.1, artifacts 2.8, assets 0.5", 47], ["Queue", "3 tasks", "mirror sync, archive, lease sweep", 10]] as const).map(([t, v, s, p]) => (
          <div key={t} className="box" style={{ padding: "12px 14px" }}><div className="hint">{t}</div><div style={{ fontSize: 22, fontWeight: 650, margin: "2px 0" }}>{v}</div><div className="hint">{s}</div><Gauge value={p} max={100} /></div>
        ))}</div>
        <AdminRunners /><AdminMirrors />
      </>}
      {sec === "runners" && <AdminRunners />}
      {sec === "mirrors" && <AdminMirrors />}
      {sec === "users" && <Box><Table rows={users} columns={[{ key: "n", header: "User", render: ([k, p]) => <><b>{p.name}</b> <span className="hint">@{k}</span></> }, { key: "r", header: "Role", render: ([k]) => <Chip tone={k === "daniel" ? "blue" : "ghost"}>{k === "daniel" ? "site admin" : "member"}</Chip> }]} /></Box>}
      {sec === "organizations" && <Box><Table rows={[["northwind", REPOS.length, 5]]} columns={[{ key: "o", header: "Organization", render: (r) => <b>{r[0]}</b> }, { key: "r", header: "Repositories", render: (r) => r[1] }, { key: "m", header: "Members", render: (r) => r[2] }]} /></Box>}
      {sec === "tasks" && <Box><Table rows={[["mirror.sync", "running"], ["repo.archive", "queued"], ["lease.sweep", "queued"]]} columns={[{ key: "k", header: "Task", render: (r) => <code>{r[0]}</code> }, { key: "s", header: "State", render: (r) => <Chip tone={r[1] === "running" ? "straw" : "ghost"}>{r[1]}</Chip> }]} /></Box>}
      {sec === "storage" && <Box><Table rows={REPOS.map((r, i) => [r.n, ["1.4 MB", "8.2 MB", "3.1 MB", "640 KB", "12 MB"][i]])} columns={[{ key: "r", header: "Repository", render: (r) => r[0] }, { key: "s", header: "Size", render: (r) => r[1] }]} /></Box>}
      {sec === "settings" && <Box title="Instance settings"><div className="list"><div>Registration<span className="end"><Chip>invite only</Chip></span></div><div>Organization creation<span className="end"><Chip>members</Chip></span></div><div>Agent features<span className="end"><Chip tone="violet">on (demo)</Chip></span></div></div></Box>}
    </div>
  );
}
