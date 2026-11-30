import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { mockFetch } from "../test-utils/mockFetch";
import { signInAs } from "../test-utils/session";
import { compareDoc } from "./pulls.fixtures";
import { PullFiles } from "./PullFiles";

it("hides and shows the file tree from the toolbar", async () => {
  render(<PullFiles owner="o" repo="r" url="/repos/bob/atlas-api/pulls/1" compare={compareDoc as never} />);
  await userEvent.click(screen.getByRole("button", { name: "Toggle file tree" }));
  expect(screen.queryByRole("navigation", { name: "Changed files" })).toBeNull();
  await userEvent.click(screen.getByRole("button", { name: "Toggle file tree" }));
  expect(screen.getByRole("navigation", { name: "Changed files" })).toBeInTheDocument();
});

it("stores the Viewed mark on the server", async () => {
  const user = signInAs({ username: "mira" });
  const calls = mockFetch({
    "GET /api/v1/repos/bob/atlas-api/pulls/1/viewed": { body: { viewed: [] } },
    "PUT /api/v1/repos/bob/atlas-api/pulls/1/viewed": { body: { viewed: ["retry.go"] } },
  });
  render(<PullFiles owner="bob" repo="atlas-api" url="/repos/bob/atlas-api/pulls/1" compare={compareDoc as never} user={user} />);
  await userEvent.click(screen.getByLabelText("Viewed retry.go"));
  expect(calls.map((c) => c.key)).toContain("PUT /api/v1/repos/bob/atlas-api/pulls/1/viewed");
  expect(await screen.findByText("1 / 1 viewed")).toBeInTheDocument();
});

it("shows the file tree beside the diff", () => {
  render(<PullFiles owner="o" repo="r" url="/repos/bob/atlas-api/pulls/1" compare={compareDoc as never} />);
  expect(screen.getByRole("navigation", { name: "Changed files" })).toBeInTheDocument();
  expect(screen.getByRole("region", { name: "Changed files" })).toBeInTheDocument();
});

describe("code review", () => {
  const overview = (over = {}) => ({ reviews: [], comments: [], requests: [], verdicts: [], decision: "" as const, owners: [{ path: "retry.go", owners: ["mira"] }], ...over });

  it("opens the composer from a line number and buffers a comment into the review", async () => {
    signInAs({ username: "mira" });
    const calls = mockFetch({ "POST /api/v1/repos/bob/atlas-api/pulls/1/review-comments": { status: 201, body: { id: "C1" } } });
    render(<PullFiles owner="bob" repo="atlas-api" url="/repos/bob/atlas-api/pulls/1" compare={compareDoc as never} overview={overview()} user={signInAs({ username: "mira" })} authorSlug="bob" onChange={vi.fn()} />);
    expect(screen.getByText("owner: @mira")).toBeInTheDocument();
    await userEvent.click(screen.getByLabelText("Comment on line 1"));
    await userEvent.type(screen.getByLabelText("Comment on retry.go:1"), "nit");
    await userEvent.click(screen.getByText("Add review comment"));
    const post = calls.find((c) => c.key.endsWith("review-comments"));
    expect(JSON.parse(String(post?.init?.body))).toMatchObject({ path: "retry.go", side: "right", line: 1, body: "nit", single: false });
  });

  it("finishes the review from the toolbar", async () => {
    const user = signInAs({ username: "mira" });
    const calls = mockFetch({ "POST /api/v1/repos/bob/atlas-api/pulls/1/reviews": { status: 201, body: { id: "V1" } } });
    render(<PullFiles owner="bob" repo="atlas-api" url="/repos/bob/atlas-api/pulls/1" compare={compareDoc as never} overview={overview()} user={user} authorSlug="bob" onChange={vi.fn()} />);
    await userEvent.click(screen.getByRole("button", { name: "Review changes" }));
    await userEvent.click(screen.getByRole("button", { name: "Approve" }));
    expect(JSON.parse(String(calls.find((c) => c.key.endsWith("/reviews"))?.init?.body))).toMatchObject({ state: "approved" });
  });

  it("queues suggestions and commits the batch", async () => {
    const user = signInAs({ username: "bob" });
    const sug = { id: "S1", review_id: "V", author: { id: "U", slug: "mira", kind: "user" }, path: "retry.go", side: "right", line: 1, commit_sha: "x", body: "```suggestion\nfixed\n```",
      body_html: "<p>fix</p>", outdated: false, resolved: false, applied: false, pending: false, created_at: "2026-01-01T00:00:00Z", edited_at: null };
    const calls = mockFetch({ "POST /api/v1/repos/bob/atlas-api/pulls/1/suggestions/apply": { body: { commit: "abc" } } });
    render(<PullFiles owner="bob" repo="atlas-api" url="/repos/bob/atlas-api/pulls/1" compare={compareDoc as never} overview={overview({ comments: [sug] })} user={user} authorSlug="bob" onChange={vi.fn()} />);
    expect(screen.getByText("+ fixed")).toBeInTheDocument();
    await userEvent.click(screen.getByText("Add to batch"));
    expect(screen.getByText("1 suggestion in batch")).toBeInTheDocument();
    await userEvent.click(screen.getByText("Commit suggestions"));
    expect(JSON.parse(String(calls.find((c) => c.key.endsWith("apply"))?.init?.body))).toEqual({ comments: ["S1"] });
  });
});

describe("failure annotations (M15)", () => {
  it("annotates a line in the diff and banners findings outside it", async () => {
    const { PullFiles: PF } = await import("./PullFiles");
    const compare = { files: [{ path: "a.go", status: "M", added: 1, deleted: 0, binary: false, hunks: [{ old_start: 1, old_lines: 1, new_start: 1, new_lines: 2, lines: [{ kind: " ", old: 1, new: 1, text: "x" }, { kind: "+", old: null, new: 2, text: "y" }] }] }] };
    const doc = { sha: "abcdef0", runs: [{ pipeline: "ci", number: 9, sha: "abcdef0", status: "completed", jobs: { j: "lint" }, failures: [
      { tool: "eslint", severity: "error", kind: "lint", path: "a.go", line: 2, message: "inline one", fingerprint: "1", first_seen_run: 9, log_ref: { job_id: "j", lines: [1, 2] } },
      { tool: "eslint", severity: "warning", kind: "lint", path: "a.go", line: 80, message: "far one", fingerprint: "2", first_seen_run: 4 }] }] };
    vi.stubGlobal("fetch", async (u: string) => new Response(JSON.stringify(u.endsWith("/failures") ? doc : {}), { status: 200, headers: { "content-type": "application/json" } }));
    const { render: r, screen: sc } = await import("@testing-library/react");
    r(<PF url="/repos/o/r/pulls/1" compare={compare as never} owner="o" repo="r" />);
    expect(await sc.findByText("inline one")).toBeInTheDocument();
    expect(sc.getByText("1 finding outside the changed lines")).toBeInTheDocument();
    expect(sc.getByText(/Failures from ci #9 \(abcdef0\)/)).toBeInTheDocument();
    vi.unstubAllGlobals();
  });
});
