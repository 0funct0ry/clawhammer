import { render, screen } from "@testing-library/react";
import { Table } from "./Table";

type R = { id: string; name: string };
const cols = [{ key: "name", header: "Name" }, { key: "x", header: "Upper", render: (r: R) => r.name.toUpperCase() }];

it("renders headers and rows", () => {
  render(<Table columns={cols} rows={[{ id: "1", name: "ada" }]} rowKey={(r) => r.id} />);
  expect(screen.getByRole("columnheader", { name: "Name" })).toBeInTheDocument();
  expect(screen.getByRole("cell", { name: "ada" })).toBeInTheDocument();
  expect(screen.getByRole("cell", { name: "ADA" })).toBeInTheDocument();
});
it("shows the empty message", () => {
  render(<Table columns={cols} rows={[]} rowKey={(r: R) => r.id} empty="Nothing here" />);
  expect(screen.getByText("Nothing here")).toBeInTheDocument();
});
