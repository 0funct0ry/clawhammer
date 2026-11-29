import { keyState, runGraph } from "./runGraph";
import type { JobJson } from "./runs";

const job = (key: string, inst: string, status: string, conclusion = "", needs: string[] = []) =>
  ({ id: inst, key, instance_id: inst, name: key, check: "", attempt: 1, status, conclusion, needs: JSON.stringify(needs) }) as unknown as JobJson;

const jobs = [job("build", "build", "completed", "success"), job("test", "test[a]", "running", "", ["build"]), job("test", "test[b]", "completed", "failure", ["build"]), job("ship", "ship", "blocked", "", ["test[a]", "test[b]"])];

it("collapses matrix instances, derives edges and depth", () => {
  const g = runGraph(jobs);
  expect(g.nodes.map((n) => [n.key, n.matrix_size, n.depth])).toEqual([["build", 1, 0], ["test", 2, 1], ["ship", 1, 2]]);
  expect(g.edges).toEqual([{ from: "build", to: "test" }, { from: "test", to: "ship" }]);
});

it("rolls instance states up, worst first, with a mix", () => {
  expect(keyState(jobs, "test")).toMatchObject({ status: "completed", conclusion: "failure", mix: { running: 1, failure: 1 } });
  expect(keyState(jobs, "build")).toMatchObject({ status: "completed", conclusion: "success" });
  expect(keyState(jobs, "ship")).toMatchObject({ status: "blocked", conclusion: "" });
});
