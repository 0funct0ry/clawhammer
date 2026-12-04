import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { vi } from "vitest";
import { mockFetch } from "../../test-utils/mockFetch";
import { GenerateNotesDialog } from "./GenerateNotesDialog";

it("posts the tag and previous tag and returns the generated notes", async () => {
  const calls = mockFetch({ "POST /api/v1/repos/bob/atlas-api/releases/generate-notes": { body: { title: "v2", body: "## Changes", truncated: false } } });
  const got = vi.fn();
  render(<GenerateNotesDialog owner="bob" repo="atlas-api" tag="v2.0.0" target="main" open onClose={() => {}} onGenerated={got} />);
  await userEvent.type(screen.getByLabelText("Previous tag"), "v1.0.0");
  await userEvent.click(screen.getByRole("button", { name: "Generate" }));
  expect(got).toHaveBeenCalledWith("## Changes", "v2");
  expect(JSON.parse(String(calls[0].init?.body))).toEqual({ tag: "v2.0.0", target: "main", previous_tag: "v1.0.0" });
});
