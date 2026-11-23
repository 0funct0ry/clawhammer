export type CodeLanguage = "go" | "yaml" | "toml" | "markdown" | "json" | "codeowners" | "shell" | "text";

export const languageLabels: Record<CodeLanguage, string> = { go: "Go", yaml: "YAML", toml: "TOML", markdown: "Markdown", json: "JSON", codeowners: "CODEOWNERS", shell: "Shell", text: "Plain text" };

/** Guess a language from a file name (`.clawhammer/pipeline.yaml` → yaml, `CODEOWNERS` → codeowners). Defaults to plain text. */
export function languageFor(fileName: string): CodeLanguage {
  const base = fileName.split("/").pop() ?? fileName;
  if (base === "CODEOWNERS") return "codeowners";
  const ext = base.includes(".") ? base.split(".").pop()!.toLowerCase() : "";
  const map: Record<string, CodeLanguage> = { go: "go", yaml: "yaml", yml: "yaml", toml: "toml", md: "markdown", markdown: "markdown", json: "json", sh: "shell", bash: "shell", zsh: "shell" };
  return map[ext] ?? "text";
}

/** Line ending of `text`: CRLF if it contains \r\n, else LF. */
export function eolOf(text: string): "LF" | "CRLF" { return text.includes("\r\n") ? "CRLF" : "LF"; }

/** 1-based line and column of offset `pos` in `text`. */
export function lineCol(text: string, pos: number): { line: number; col: number } {
  const before = text.slice(0, pos);
  const line = before.split("\n").length;
  return { line, col: pos - (before.lastIndexOf("\n") + 1) + 1 };
}
