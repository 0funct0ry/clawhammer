import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { useState } from "react";
import { Segmented } from "./Segmented";

const opts = [{ value: "a", label: "A" }, { value: "b", label: "B" }, { value: "c", label: "C" }];
function Wrap() {
  const [v, setV] = useState("a");
  return <Segmented label="mode" options={opts} value={v} onChange={setV} />;
}

it("selects by click and arrow keys", async () => {
  render(<Wrap />);
  expect(screen.getByRole("radio", { name: "A" })).toHaveAttribute("aria-checked", "true");
  await userEvent.click(screen.getByRole("radio", { name: "B" }));
  expect(screen.getByRole("radio", { name: "B" })).toHaveAttribute("aria-checked", "true");
  await userEvent.keyboard("{ArrowRight}");
  expect(screen.getByRole("radio", { name: "C" })).toHaveAttribute("aria-checked", "true");
  await userEvent.keyboard("{ArrowRight}");
  expect(screen.getByRole("radio", { name: "A" })).toHaveAttribute("aria-checked", "true");
});
