import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { RunInputField } from "./RunInputField";

it("renders a text box for strings with the required mark and description", async () => {
  const on = vi.fn();
  render(<RunInputField name="version" spec={{ type: "string", required: true, description: "Release version" }} value="" onChange={on} />);
  expect(screen.getByText("Release version")).toBeInTheDocument();
  await userEvent.type(screen.getByLabelText("version *"), "1");
  expect(on).toHaveBeenCalledWith("1");
});

it("renders a number input", () => {
  render(<RunInputField name="count" spec={{ type: "number" }} value="3" onChange={() => {}} />);
  expect(screen.getByLabelText("count")).toHaveAttribute("type", "number");
});

it("renders a switch for booleans that reports true or false", async () => {
  const on = vi.fn();
  render(<RunInputField name="dry_run" spec={{ type: "bool" }} value="false" onChange={on} />);
  await userEvent.click(screen.getByRole("switch", { name: "dry_run" }));
  expect(on).toHaveBeenCalledWith("true");
});

it("renders a custom select for choices", async () => {
  const on = vi.fn();
  render(<RunInputField name="env" spec={{ type: "choice", options: ["staging", "prod"] }} value="staging" onChange={on} />);
  await userEvent.click(screen.getByRole("combobox", { name: "env" }));
  await userEvent.click(screen.getByRole("option", { name: "prod" }));
  expect(on).toHaveBeenCalledWith("prod");
});

it("shows an error", () => {
  render(<RunInputField name="x" spec={{ type: "string" }} value="" onChange={() => {}} error="required" />);
  expect(screen.getByRole("alert")).toHaveTextContent("required");
});
