import { act, render, screen } from "@testing-library/react";
import { PipelineDiagnostics } from "./PipelineDiagnostics";
import { mockFetch } from "../../test-utils/mockFetch";

const bad = { files: [{ path: "p", ok: false, errors: [{ severity: "error", code: "parse.unknown_key", pointer: "/x", line: 2, col: 1, message: 'Unknown key "x".' }], warnings: [] }] };

it("debounces validation by 400 ms and shows the findings", async () => {
  vi.useFakeTimers();
  const calls = mockFetch({ "POST /api/v1/pipelines/validate": { body: bad } });
  const got = vi.fn();
  const { rerender } = render(<PipelineDiagnostics path=".clawhammer/pipeline.yaml" content="a" onResult={got} />);
  rerender(<PipelineDiagnostics path=".clawhammer/pipeline.yaml" content="ab" onResult={got} />);
  await act(async () => { await vi.advanceTimersByTimeAsync(399); });
  expect(calls).toHaveLength(0);
  await act(async () => { await vi.advanceTimersByTimeAsync(2); });
  expect(calls).toHaveLength(1);
  expect(JSON.parse(String(calls[0].init?.body)).files[0]).toEqual({ path: ".clawhammer/pipeline.yaml", content: "ab" });
  expect(screen.getByText("parse.unknown_key")).toBeInTheDocument();
  expect(got).toHaveBeenCalledWith(bad.files[0].errors);
  vi.useRealTimers();
});

it("confirms a valid file", async () => {
  vi.useFakeTimers();
  mockFetch({ "POST /api/v1/pipelines/validate": { body: { files: [{ path: "p", ok: true, errors: [], warnings: [] }] } } });
  render(<PipelineDiagnostics path=".clawhammer/pipeline.yaml" content="ok" />);
  await act(async () => { await vi.advanceTimersByTimeAsync(450); });
  expect(screen.getByRole("status")).toHaveTextContent("Pipeline is valid");
  vi.useRealTimers();
});
