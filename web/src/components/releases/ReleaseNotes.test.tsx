import { render, screen } from "@testing-library/react";
import { mockFetch } from "../../test-utils/mockFetch";
import { ReleaseNotes } from "./ReleaseNotes";

it("shows the text, then the server-rendered HTML", async () => {
  mockFetch({ "POST /api/v1/markdown": { body: { html: "<p><strong>Rendered</strong></p>" } } });
  render(<ReleaseNotes text="**Rendered**" owner="bob" repo="atlas-api" />);
  expect(screen.getByText("**Rendered**")).toBeInTheDocument();
  expect(await screen.findByText("Rendered")).toBeInTheDocument();
});
