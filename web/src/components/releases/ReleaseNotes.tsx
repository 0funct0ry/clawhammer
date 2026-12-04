import { useEffect, useState } from "react";
import { api } from "../../lib/api";
import { Markdown } from "../Markdown";

/** Release notes rendered by the server's Markdown renderer (POST /markdown), so #N and @name links match the saved result. Shows plain text until the HTML arrives. */
export function ReleaseNotes({ text, owner, repo }: { text: string; owner: string; repo: string }) {
  const [html, setHtml] = useState<string>();
  useEffect(() => {
    let live = true;
    api<{ html: string }>("POST", "/markdown", { text, owner, repo }).then((r) => live && setHtml(r.html)).catch(() => undefined);
    return () => { live = false; };
  }, [text, owner, repo]);
  return html === undefined ? <p className="m-0 whitespace-pre-wrap text-[13px]">{text}</p> : <Markdown html={html} />;
}
