import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Table } from "./Table";

it("renders rows and handles clicks", async () => {
  const fn = vi.fn();
  const { container } = render(<Table columns={[{ key: "n", header: "Name", render: (r: { n: string }) => r.n }]} rows={[{ n: "one" }, { n: "two" }]} onRowClick={fn} />);
  expect(container.querySelector("table")).toHaveClass("t");
  expect(container.querySelectorAll("[data-row]")).toHaveLength(2);
  await userEvent.click(screen.getByText("two"));
  expect(fn).toHaveBeenCalledWith({ n: "two" });
});
