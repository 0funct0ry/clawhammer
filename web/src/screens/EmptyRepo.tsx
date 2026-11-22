import { Box } from "../components/Box";
import { CopyField } from "../components/CopyField";

/**
 * Empty-Repository page body: HTTP clone instructions with copy buttons for the three ways to
 * get a first commit in (create locally, push an existing clone). `url` is the HTTP clone URL;
 * the PAT hint explains that the password is a Personal Access Token.
 */
export function EmptyRepo({ url, branch }: { url: string; branch: string }) {
  const create = `git init -b ${branch}\ngit add .\ngit commit -m "Initial commit"\ngit remote add origin ${url}\ngit push -u origin ${branch}`;
  return (
    <Box title="Quick setup">
      <div style={{ padding: 14, display: "grid", gap: 14 }}>
        <div><h5 style={{ margin: "0 0 6px" }}>Clone over HTTP</h5><CopyField label="HTTP clone URL" value={url} />
          <p className="hint" style={{ marginTop: 6 }}>When Git asks for a password, use a <a href="/settings/tokens">Personal Access Token</a>.</p></div>
        <div><h5 style={{ margin: "0 0 6px" }}>Push a new local Repository</h5><CopyField label="Push commands" value={create.replaceAll("\n", " && ")} />
          <pre className="mono" style={{ margin: "8px 0 0", whiteSpace: "pre-wrap" }}>{create}</pre></div>
        <div><h5 style={{ margin: "0 0 6px" }}>Push an existing Repository</h5><CopyField label="Existing push commands" value={`git remote add origin ${url} && git push -u origin ${branch}`} /></div>
      </div>
    </Box>
  );
}
