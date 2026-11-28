import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { expect, it, vi } from "vitest";
import { mockFetch } from "../../test-utils/mockFetch";
import { ForkPullPanel } from "./ForkPullPanel";

it("renders nothing without forks", async () => {
  mockFetch({ "GET /api/v1/repos/a/b/forks": { body: { forks: [] } } });
  const { container } = render(<ForkPullPanel owner="a" repo="b" base="main" onCreated={() => {}} />);
  await waitFor(() => expect(container).toBeEmptyDOMElement());
});

it("opens a cross-repository Pull Request with head_repo", async () => {
  const onCreated = vi.fn();
  const calls = mockFetch({
    "GET /api/v1/repos/a/b/forks": { body: { forks: [{ owner: "tom", name: "b" }] } },
    "GET /api/v1/repos/tom/b/refs/branches": { body: { items: [{ name: "fix" }] } },
    "GET /api/v1/repos/a/b/pulls/template": { body: { body: "" } },
    "POST /api/v1/repos/a/b/pulls": { status: 201, body: { number: 3 } },
  });
  render(<ForkPullPanel owner="a" repo="b" base="main" onCreated={onCreated} />);
  await userEvent.click(await screen.findByRole("combobox", { name: "head repository" }));
  await userEvent.click(await screen.findByRole("option", { name: "tom/b" }));
  await userEvent.click(await screen.findByRole("combobox", { name: "compare" }));
  await userEvent.click(await screen.findByRole("option", { name: /fix/ }));
  await userEvent.type(await screen.findByLabelText("Pull Request title"), "Fix it");
  await userEvent.click(screen.getByRole("button", { name: "Create Pull Request" }));
  await waitFor(() => expect(onCreated).toHaveBeenCalled());
  const post = calls.find((c) => c.key.startsWith("POST"))!;
  expect(JSON.parse(String(post.init?.body))).toMatchObject({ head: "fix", head_repo: "tom/b", base: "main", title: "Fix it" });
});
