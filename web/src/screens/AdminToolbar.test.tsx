import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { vi } from "vitest";
import { AdminPager, AdminToolbar } from "./AdminToolbar";

it("reports search text and hides the pager for a single page", async () => {
  const onQ = vi.fn();
  render(<><AdminToolbar label="Search things" q="" onQ={onQ} sort="a" onSort={() => {}} sorts={[{ value: "a", label: "A" }]} /><AdminPager page={1} pageCount={1} onChange={() => {}} /></>);
  await userEvent.type(screen.getByLabelText("Search things"), "x");
  expect(onQ).toHaveBeenCalledWith("x");
  expect(screen.queryByRole("navigation", { name: "Pagination" })).toBeNull();
});
