import { fireEvent, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { mockFetch } from "../test-utils/mockFetch";
import { MarkdownEditor } from "./MarkdownEditor";

function Host({ onSubmit }: { onSubmit?: () => void }) {
  const [v, setV] = useState("");
  return <MarkdownEditor label="Body" value={v} onChange={setV} owner="bob" repo="atlas-api" onSubmit={onSubmit} />;
}

it("previews server-rendered Markdown", async () => {
  mockFetch({ "POST /api/v1/markdown": { body: { html: "<p>see <a href='/bob/atlas-api/issues/2'>#2</a></p>" } } });
  render(<Host />);
  await userEvent.type(screen.getByLabelText("Body"), "see #2");
  await userEvent.click(screen.getByRole("tab", { name: "Preview" }));
  expect(await screen.findByRole("link", { name: "#2" })).toHaveAttribute("href", "/bob/atlas-api/issues/2");
});

it("offers @mention completions and inserts the pick", async () => {
  mockFetch({ "GET /api/v1/mentionables": { body: { principals: [{ id: "1", slug: "scout", kind: "agent" }] } } });
  render(<Host />);
  const ta = screen.getByLabelText("Body");
  await userEvent.type(ta, "ping @sc");
  await userEvent.click(await screen.findByRole("option", { name: /@scout/ }));
  expect(ta).toHaveValue("ping @scout ");
});

it("submits on ⌘Enter", async () => {
  const onSubmit = vi.fn();
  render(<Host onSubmit={onSubmit} />);
  await userEvent.type(screen.getByLabelText("Body"), "x{Meta>}{Enter}{/Meta}");
  expect(onSubmit).toHaveBeenCalled();
});

it("toolbar bold wraps the selection", async () => {
  render(<Host />);
  const ta = screen.getByLabelText("Body") as HTMLTextAreaElement;
  await userEvent.type(ta, "word");
  ta.setSelectionRange(0, 4);
  await userEvent.click(screen.getByRole("button", { name: "Bold" }));
  expect(ta).toHaveValue("**word**");
});

it("toolbar task list and quote prefix lines", async () => {
  render(<Host />);
  const ta = screen.getByLabelText("Body");
  await userEvent.type(ta, "item");
  await userEvent.click(screen.getByRole("button", { name: "Task list" }));
  expect(ta).toHaveValue("- [ ] item");
  await userEvent.click(screen.getByRole("button", { name: "Quote" }));
  expect(ta).toHaveValue("> - [ ] item");
});

it("only offers Insert suggestion in review contexts, and inserts a suggestion fence", async () => {
  const { unmount } = render(<Host />);
  expect(screen.queryByRole("button", { name: "Insert suggestion" })).toBeNull();
  unmount();
  function S() { const [v, setV] = useState("old"); return <MarkdownEditor label="Body" value={v} onChange={setV} owner="o" repo="r" suggest />; }
  render(<S />);
  (screen.getByLabelText("Body") as HTMLTextAreaElement).setSelectionRange(0, 3);
  await userEvent.click(screen.getByRole("button", { name: "Insert suggestion" }));
  expect(screen.getByLabelText("Body")).toHaveValue("```suggestion\nold\n```");
});

it("passes pasted files to onFiles and renders the actions slot", () => {
  const onFiles = vi.fn();
  render(<MarkdownEditor label="Body" value="" onChange={() => {}} owner="o" repo="r" onFiles={onFiles} actions={<button>Comment</button>} />);
  const f = new File(["x"], "a.png", { type: "image/png" });
  fireEvent.paste(screen.getByLabelText("Body"), { clipboardData: { files: [f] } });
  expect(onFiles).toHaveBeenCalledWith([f]);
  expect(screen.getByRole("button", { name: "Comment" })).toBeInTheDocument();
});
