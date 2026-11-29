import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { Router } from "../../router/Router";
import { PipelineHeader } from "./PipelineHeader";

const props = { name: "ci", stem: "pipeline", path: ".clawhammer/pipeline.yaml", format: "yaml", errors: 2, warnings: 1, refName: "main", refs: ["main", "dev"], onRef: () => {}, editTo: "/o/r/edit/main/.clawhammer/pipeline.yaml" };

it("shows identity, counts and the edit link", () => {
  render(<Router><PipelineHeader {...props} /></Router>);
  expect(screen.getByText("ci")).toBeInTheDocument();
  expect(screen.getByText("2 errors")).toBeInTheDocument();
  expect(screen.getByText("1 warning")).toBeInTheDocument();
  expect(screen.getByRole("link", { name: "Edit Pipeline" })).toHaveAttribute("href", props.editTo);
});

it("switches the ref with the custom select", async () => {
  const pick = vi.fn();
  render(<Router><PipelineHeader {...props} onRef={pick} /></Router>);
  await userEvent.click(screen.getByRole("combobox", { name: "Ref" }));
  await userEvent.click(screen.getByRole("option", { name: "ref: dev" }));
  expect(pick).toHaveBeenCalledWith("dev");
});
