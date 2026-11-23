import { eolOf, languageFor, lineCol } from "./codeLanguages";

it.each([
  ["main.go", "go"], [".clawhammer/pipeline.yaml", "yaml"], ["a.yml", "yaml"], ["x.toml", "toml"], ["README.md", "markdown"],
  ["package.json", "json"], ["docs/CODEOWNERS", "codeowners"], ["run.sh", "shell"], ["notes.xyz", "text"], ["Makefile", "text"],
])("%s → %s", (f, l) => expect(languageFor(f)).toBe(l));

it("detects EOL", () => { expect(eolOf("a\r\nb")).toBe("CRLF"); expect(eolOf("a\nb")).toBe("LF"); });
it("computes line and column", () => {
  expect(lineCol("ab\ncde", 0)).toEqual({ line: 1, col: 1 });
  expect(lineCol("ab\ncde", 5)).toEqual({ line: 2, col: 3 });
});
