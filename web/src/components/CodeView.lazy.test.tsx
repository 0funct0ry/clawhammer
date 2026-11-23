import { render } from "@testing-library/react";
import { CodeView } from "./CodeView";

const impl = vi.hoisted(() => vi.fn());
vi.mock("./ui/CodeEditorImpl", () => { impl(); return { default: () => null }; });

it("read-only CodeView never loads the CodeMirror chunk", async () => {
  render(<CodeView code={"package main\n"} lang="go" />);
  await Promise.resolve();
  expect(impl).not.toHaveBeenCalled();
});
