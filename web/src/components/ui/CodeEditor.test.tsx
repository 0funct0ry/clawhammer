import { act, render, screen, waitFor } from "@testing-library/react";
import { useState } from "react";
import { CodeEditor, type Validate } from "./CodeEditor";

const yamlCheck: Validate = (t) => {
  const bad = t.split("\n").findIndex((l) => /^\s*\t/.test(l));
  return bad === -1 ? null : { line: bad + 1, msg: "tabs are not allowed" };
};

function Host({ initial, validate }: { initial: string; validate?: Validate }) {
  const [v, setV] = useState(initial);
  return <CodeEditor value={v} onChange={setV} language="yaml" fileName=".clawhammer/pipeline.yaml" validate={validate} actions={<button>Save</button>} />;
}

it("shows the file name, language badge, actions slot and status bar", async () => {
  render(<Host initial={"a: 1\nb: 2\n"} />);
  expect(screen.getByText(".clawhammer/pipeline.yaml")).toBeInTheDocument();
  expect(screen.getByText("YAML")).toBeInTheDocument();
  expect(screen.getByRole("button", { name: "Save" })).toBeInTheDocument();
  expect(screen.getByText("Ln 1, Col 1")).toBeInTheDocument();
  expect(screen.getByText("UTF-8")).toBeInTheDocument();
  expect(screen.getByText("LF")).toBeInTheDocument();
  await waitFor(() => expect(document.querySelector(".cm-editor")).not.toBeNull());
});

it("valid input shows ✓ and no gutter marker", async () => {
  render(<Host initial={"a: 1"} validate={yamlCheck} />);
  expect(screen.getByText(/✓ Valid/)).toBeInTheDocument();
  await waitFor(() => expect(document.querySelector(".cm-editor")).not.toBeNull());
  expect(document.querySelector(".cwh-err-marker")).toBeNull();
});

it("the validate hook marks the gutter and shows ✗ with the line", async () => {
  render(<Host initial={"a: 1\n\tb: 2"} validate={yamlCheck} />);
  expect(screen.getByText(/✗ Line 2: tabs are not allowed/)).toBeInTheDocument();
  await waitFor(() => expect(document.querySelector(".cwh-err-marker")).not.toBeNull());
  expect([...document.querySelectorAll(".cwh-err-marker")].map((m) => m.getAttribute("title"))).toContain("tabs are not allowed");
});

it("the CodeMirror view is lazily mounted with an accessible label", async () => {
  render(<Host initial="x" />);
  await act(async () => {});
  await waitFor(() => expect(document.querySelector(".cm-content")).toHaveAttribute("aria-label", ".clawhammer/pipeline.yaml"));
});
