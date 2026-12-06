import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { useState } from "react";
import { CodeEditor } from "./CodeEditor";

// Own file: React.lazy caches the loaded chunk per module, so this test must be the first to mount CodeEditor.
function Host() {
  const [v, setV] = useState("# title\n");
  return <CodeEditor value={v} onChange={setV} language="markdown" label="File contents" />;
}

it("hands focus and caret from the loading textarea to CodeMirror, so typing does not reach global shortcuts", async () => {
  render(<Host />);
  const fallback = screen.getByRole("textbox", { name: "File contents" });
  expect(fallback.tagName).toBe("TEXTAREA");
  fallback.focus();
  fireEvent.change(fallback, { target: { value: "# title\nt", selectionStart: 9 } });
  (fallback as HTMLTextAreaElement).setSelectionRange(9, 9);
  fireEvent.select(fallback);

  await waitFor(() => expect(document.querySelector(".cm-content")).not.toBeNull());
  const content = document.querySelector(".cm-content")!;
  await waitFor(() => expect(content.contains(document.activeElement) || document.activeElement === content).toBe(true));
  expect(content.textContent).toContain("t");
});
