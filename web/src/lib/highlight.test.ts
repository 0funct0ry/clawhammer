import { highlightLine } from "./highlight";

describe("highlightLine", () => {
  it("marks Go keywords, strings, comments and numbers", () => {
    const t = highlightLine('\treturn "x" // done 3', "go");
    expect(t.find((x) => x.cls === "k")?.text).toBe("return");
    expect(t.find((x) => x.cls === "s")?.text).toBe('"x"');
    expect(t.find((x) => x.cls === "c")?.text).toBe("// done 3");
  });
  it("marks YAML keys and TOML sections", () => {
    expect(highlightLine("  image: golang", "yaml")[1]).toEqual({ text: "image", cls: "k" });
    expect(highlightLine("[jobs.test]", "toml")[0]).toEqual({ text: "[jobs.test]", cls: "k" });
    expect(highlightLine('name = "ci"', "toml")[0]).toEqual({ text: "name", cls: "f" });
  });
  it("keeps the text intact", () => {
    const line = "for attempt := 1; attempt < b.MaxAttempts; attempt++ {";
    expect(highlightLine(line, "go").map((t) => t.text).join("")).toBe(line);
  });
});
