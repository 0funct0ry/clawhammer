import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { mockFetch } from "../../test-utils/mockFetch";
import { EditRepoDetailsDialog } from "./EditRepoDetailsDialog";

const initial = { description: "Old", website: "", topics: ["go"] };

it("PATCHes description, website and split topics, then reports the saved values", async () => {
  const calls = mockFetch({ "PATCH /api/v1/repos/a/b": { body: {} } });
  const onSaved = vi.fn();
  render(<EditRepoDetailsDialog owner="a" repo="b" initial={initial} open onClose={() => {}} onSaved={onSaved} />);
  await userEvent.clear(screen.getByLabelText("Topics"));
  await userEvent.type(screen.getByLabelText("Topics"), "Git, cli  go");
  await userEvent.type(screen.getByLabelText("Website"), "https://x.io");
  await userEvent.click(screen.getByRole("button", { name: "Save changes" }));
  await waitFor(() => expect(onSaved).toHaveBeenCalledWith({ description: "Old", website: "https://x.io", topics: ["cli", "git", "go"] }));
  expect(JSON.parse(String(calls[0].init?.body)).topics).toEqual(["Git", "cli", "go"]);
});

it("shows a refusal inline and stays open", async () => {
  mockFetch({ "PATCH /api/v1/repos/a/b": { status: 422, body: { rule: "repo.invalid_topic", detail: "topics are up to 35 characters" } } });
  const onSaved = vi.fn();
  render(<EditRepoDetailsDialog owner="a" repo="b" initial={initial} open onClose={() => {}} onSaved={onSaved} />);
  await userEvent.click(screen.getByRole("button", { name: "Save changes" }));
  expect(await screen.findByRole("alert")).toHaveTextContent("35 characters");
  expect(onSaved).not.toHaveBeenCalled();
});
