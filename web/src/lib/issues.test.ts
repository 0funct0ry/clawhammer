import { eventText, hasFilter, parseEvent, toggleFilter, withState } from "./issues";

it("toggles filter tokens and quotes values with spaces", () => {
  expect(toggleFilter("is:open", "label", "bug")).toBe("is:open label:bug");
  expect(toggleFilter("is:open label:bug", "label", "bug")).toBe("is:open");
  expect(toggleFilter("is:open", "label", "help wanted")).toBe('is:open label:"help wanted"');
  expect(hasFilter('is:open label:"help wanted"', "label", "help wanted")).toBe(true);
});

it("switches the state token", () => {
  expect(withState("is:open label:bug retry", "closed")).toBe("is:closed label:bug retry");
});

it("describes timeline events and tolerates malformed JSON", () => {
  expect(eventText(parseEvent('{"type":"labeled","label":"bug"}'))).toBe("added the bug label");
  expect(eventText(parseEvent('{"type":"closed","reason":"not_planned"}'))).toBe("closed this as not planned");
  expect(eventText(parseEvent('{"type":"closed","commit":"abcdef0123"}'))).toBe("closed this in commit abcdef0");
  expect(parseEvent("nope").type).toBe("unknown");
});
