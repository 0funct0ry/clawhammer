import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { release } from "../../lib/releases.fixtures";
import { Router } from "../../router/Router";
import { mockFetch } from "../../test-utils/mockFetch";
import { ReleaseCard } from "./ReleaseCard";

it("shows the tag, state badge and a collapsible Assets section; Edit only for writers", async () => {
  mockFetch({ "POST /api/v1/markdown": { body: { html: "<p>Hello</p>" } } });
  const { rerender } = render(<Router><ReleaseCard owner="bob" repo="atlas-api" release={{ ...release, draft: true }} canWrite /></Router>);
  expect(screen.getByRole("link", { name: "v1.0.0" })).toHaveAttribute("href", "/bob/atlas-api/releases/tag/v1.0.0");
  expect(screen.getByText("Draft")).toBeInTheDocument();
  expect(screen.getByRole("link", { name: "Edit" })).toBeInTheDocument();
  expect(screen.queryByRole("list", { name: "Assets" })).toBeNull();
  await userEvent.click(screen.getByRole("button", { name: /Assets/ }));
  expect(screen.getByRole("list", { name: "Assets" })).toBeInTheDocument();
  rerender(<Router><ReleaseCard owner="bob" repo="atlas-api" release={release} canWrite={false} /></Router>);
  expect(screen.queryByRole("link", { name: "Edit" })).toBeNull();
});
