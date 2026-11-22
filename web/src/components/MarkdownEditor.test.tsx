import { render, screen } from "@testing-library/react";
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
