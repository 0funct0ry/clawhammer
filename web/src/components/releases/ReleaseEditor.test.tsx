import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { release } from "../../lib/releases.fixtures";
import { Router } from "../../router/Router";
import { mockFetch } from "../../test-utils/mockFetch";
import { ReleaseEditor } from "./ReleaseEditor";

const props = { owner: "bob", repo: "atlas-api", branches: ["main"], tags: ["v0.9.0"], defaultBranch: "main" };
const api = "/api/v1/repos/bob/atlas-api/releases";

it("hints that a new tag is created on publish, and publishes with a POST", async () => {
  const calls = mockFetch({ [`POST ${api}`]: { status: 201, body: release } });
  render(<Router><ReleaseEditor {...props} /></Router>);
  await userEvent.type(screen.getByLabelText("Tag"), "v1.0.0");
  expect(screen.getByText(/will be created on main when you publish/)).toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: "Publish release" }));
  const body = JSON.parse(String(calls.find((c) => c.key === `POST ${api}`)?.init?.body));
  expect(body).toMatchObject({ tag_name: "v1.0.0", draft: false, target: "main" });
});

it("saves a draft and says an existing tag is used as is", async () => {
  const calls = mockFetch({ [`POST ${api}`]: { status: 201, body: { ...release, draft: true } } });
  render(<Router><ReleaseEditor {...props} /></Router>);
  await userEvent.type(screen.getByLabelText("Tag"), "v0.9.0");
  expect(screen.getByText("Uses the existing tag v0.9.0.")).toBeInTheDocument();
  await userEvent.click(screen.getByRole("button", { name: "Save draft" }));
  expect(JSON.parse(String(calls[0].init?.body)).draft).toBe(true);
});

it("locks the tag of a published Release and offers Update", () => {
  mockFetch({});
  render(<Router><ReleaseEditor {...props} release={release} /></Router>);
  expect(screen.getByLabelText("Tag")).toBeDisabled();
  expect(screen.getByRole("button", { name: "Update release" })).toBeInTheDocument();
  expect(screen.queryByRole("button", { name: "Save draft" })).toBeNull();
});

it("asks before discarding unsaved changes", async () => {
  mockFetch({});
  render(<Router><ReleaseEditor {...props} /></Router>);
  await userEvent.type(screen.getByLabelText("Title"), "x");
  await userEvent.click(screen.getByRole("button", { name: "Cancel" }));
  expect(screen.getByRole("dialog", { name: "Discard your changes?" })).toBeInTheDocument();
});
