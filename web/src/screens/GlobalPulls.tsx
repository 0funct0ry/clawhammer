import { useEffect, useState } from "react";
import { Box } from "../components/Box";
import { Input } from "../components/Input";
import { PullRow } from "../components/PullRow";
import type { IssuePage } from "../lib/issues";
import { useApiGet } from "../lib/useApiGet";

/** Pull Requests across every Repository you can read (/pulls, GET /search/pulls), searched with the Issue syntax ("is:pr" implied); starts at `is:open author:@me`. */
export function GlobalPulls() {
  const [text, setText] = useState("is:open author:@me");
  const [q, setQ] = useState(text);
  useEffect(() => { const t = setTimeout(() => setQ(text), 250); return () => clearTimeout(t); }, [text]);
  const s = useApiGet<IssuePage>(`/search/pulls?q=${encodeURIComponent(q)}`);
  return (
    <div className="page">
      <h1 className="h1">Pull Requests</h1>
      <div className="row" style={{ margin: "10px 0" }}><Input style={{ maxWidth: 520 }} aria-label="Filter Pull Requests" value={text} onChange={(e) => setText(e.target.value)} /></div>
      <Box plain title={<><b>{s.data?.open_count ?? 0} open</b><span className="hint">{s.data?.closed_count ?? 0} closed</span></>} right="j / k to move, o to open">
        {s.loading && <p className="sub" role="status" style={{ padding: 12 }}>Loading…</p>}
        <div className="list">
          {s.data?.issues.map((i) => <PullRow key={i.id} issue={i} showRepo />)}
          {s.data && s.data.issues.length === 0 && <div className="empty">No Pull Requests match <code>{q}</code>.</div>}
        </div>
      </Box>
    </div>
  );
}
