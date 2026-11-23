import { insert, link, prefixLines, suggestion, wrap } from "./markdownFormat";

it("wrap surrounds the selection and keeps it selected", () => {
  const e = wrap("hello world", 6, 11, "**");
  expect(e.text).toBe("hello **world**");
  expect(e.text.slice(e.start, e.end)).toBe("world");
});
it("wrap with nothing selected inserts a placeholder", () => {
  const e = wrap("", 0, 0, "_");
  expect(e.text).toBe("_text_");
  expect(e.text.slice(e.start, e.end)).toBe("text");
});
it("prefixLines handles multiple lines and numbering", () => {
  expect(prefixLines("a\nb\nc", 0, 3, "- ").text).toBe("- a\n- b\nc");
  expect(prefixLines("a\nb", 0, 3, (i) => `${i + 1}. `).text).toBe("1. a\n2. b");
});
it("prefixLines works from mid-line", () => {
  expect(prefixLines("one\ntwo", 5, 5, "> ").text).toBe("one\n> two");
});
it("insert places the caret after", () => {
  const e = insert("a b", 1, 2, "@");
  expect(e.text).toBe("a@b");
  expect(e.start).toBe(2);
});
it("suggestion wraps selected lines in a suggestion fence", () => {
  const e = suggestion("x\nold line\ny", 2, 10);
  expect(e.text).toBe("x\n```suggestion\nold line\n```\ny");
  expect(e.text.slice(e.start, e.end)).toBe("old line");
});
it("suggestion starts on a new line mid-line", () => {
  expect(suggestion("abc", 3, 3).text).toBe("abc\n```suggestion\n\n```");
});
it("link selects the url placeholder", () => {
  const e = link("see docs", 4, 8);
  expect(e.text).toBe("see [docs](url)");
  expect(e.text.slice(e.start, e.end)).toBe("url");
});
