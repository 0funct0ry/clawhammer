import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";

/** Types into a CodeEditor: waits for the lazy CodeMirror chunk to replace the textarea fallback, focuses the labelled editor and pastes `text` (CodeMirror handles paste reliably under jsdom, key-by-key typing drops characters). */
export async function typeInEditor(label: string, text: string): Promise<void> {
  await waitFor(() => expect(document.querySelector(".cm-content")).not.toBeNull());
  await userEvent.click(screen.getByLabelText(label));
  await userEvent.paste(text);
}
