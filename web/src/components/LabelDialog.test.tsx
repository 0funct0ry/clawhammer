import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { bug } from "../screens/issues.fixtures";
import { mockFetch } from "../test-utils/mockFetch";
import { LabelDialog } from "./LabelDialog";

it("creates a label with a picked colour", async () => {
  const onSaved = vi.fn();
  const calls = mockFetch({ "POST /api/v1/repos/bob/atlas-api/labels": { status: 201, body: {} } });
  render(<LabelDialog open owner="bob" repo="atlas-api" onClose={() => {}} onSaved={onSaved} />);
  await userEvent.type(screen.getByLabelText("Name"), "urgent");
  await userEvent.click(screen.getByRole("radio", { name: "#fbca04" }));
  await userEvent.click(screen.getByRole("button", { name: "Create label" }));
  expect(JSON.parse(String(calls[0].init?.body))).toEqual({ name: "urgent", description: "", color: "fbca04" });
  expect(onSaved).toHaveBeenCalled();
});

it("edits by name, validates, and shows server errors", async () => {
  mockFetch({ "PATCH /api/v1/repos/bob/atlas-api/labels/bug": { status: 409, body: { rule: "label.exists", title: "Conflict", detail: "label exists" } } });
  render(<LabelDialog open owner="bob" repo="atlas-api" label={bug} onClose={() => {}} onSaved={() => {}} />);
  expect(screen.getByLabelText("Name")).toHaveValue("bug");
  await userEvent.clear(screen.getByLabelText("Hex colour"));
  await userEvent.click(screen.getByRole("button", { name: "Save changes" }));
  expect(await screen.findByText("Colour must be 6 hex digits.")).toBeInTheDocument();
  await userEvent.type(screen.getByLabelText("Hex colour"), "00ff00");
  await userEvent.click(screen.getByRole("button", { name: "Save changes" }));
  expect(await screen.findByRole("alert")).toBeInTheDocument();
});
