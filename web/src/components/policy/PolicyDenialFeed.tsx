import { Box } from "../Box";
import { Chip } from "../Chip";
import { useApiGet } from "../../lib/useApiGet";

interface Denial { at: string; agent: string; rule: string; subject: string }

/** Recent refusals of this Repository's Agents (rule, path or branch), newest first; `rev` re-fetches after a change. Admins only. */
export function PolicyDenialFeed({ owner, repo, rev = 0 }: { owner: string; repo: string; rev?: number }) {
  const r = useApiGet<{ denials: Denial[] }>(`/repos/${encodeURIComponent(owner)}/${encodeURIComponent(repo)}/policy/denials?v=${rev}`);
  const items = r.data?.denials ?? [];
  return (
    <Box title="Denials" right="most recent first">
      {r.loading ? <p className="sub px-3" role="status">Loading…</p> : items.length === 0 ? <p className="sub px-3 pb-3">No Agent has been refused here yet.</p> : (
        <ul className="m-0 list-none p-0">
          {items.map((d, i) => (
            <li key={i} className="flex flex-wrap items-center gap-2 border-t border-border px-3 py-2 text-[13px]">
              <Chip tone="violet">{d.agent}</Chip><Chip tone="err">{d.rule}</Chip>
              <code>{d.subject || "—"}</code><span className="ml-auto text-xs text-muted-foreground">{new Date(d.at).toLocaleString()}</span>
            </li>
          ))}
        </ul>
      )}
    </Box>
  );
}
