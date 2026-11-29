import { parseAnsi, stripAnsi } from "./ansi";

describe("parseAnsi", () => {
  it("returns plain text as one segment", () => {
    expect(parseAnsi("hello")).toEqual([{ text: "hello" }]);
  });
  it("applies 16 colours, bold and reset", () => {
    const s = parseAnsi("\x1b[1;31merr\x1b[0m ok");
    expect(s[0]).toMatchObject({ text: "err", bold: true, fg: "#cd3131" });
    expect(s[1]).toEqual({ text: " ok" });
  });
  it("supports 256 and truecolor", () => {
    expect(parseAnsi("\x1b[38;5;196mx")[0].fg).toBe("rgb(255,0,0)");
    expect(parseAnsi("\x1b[48;2;1;2;3mx")[0].bg).toBe("rgb(1,2,3)");
  });
  it("supports dim, italic, underline", () => {
    expect(parseAnsi("\x1b[2;3;4mx")[0]).toMatchObject({ dim: true, italic: true, underline: true });
  });
  it("drops non-SGR escapes", () => {
    expect(parseAnsi("a\x1b[2Kb\x1b[1Ac\x1b]0;title\x07d").map((s) => s.text).join("")).toBe("abcd");
  });
  it("never yields markup-bearing output beyond text", () => {
    expect(parseAnsi("<img src=x onerror=alert(1)>")[0].text).toBe("<img src=x onerror=alert(1)>");
  });
});

it("stripAnsi removes escapes", () => {
  expect(stripAnsi("\x1b[32mgreen\x1b[0m")).toBe("green");
});
