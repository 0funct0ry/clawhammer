import { render, screen } from "@testing-library/react";
import { ThemePane } from "./ThemePane";

it("scopes the theme attribute and labels the region", () => {
  render(<ThemePane theme="dark"><i>x</i></ThemePane>);
  const r = screen.getByRole("region", { name: "dark theme" });
  expect(r).toHaveAttribute("data-theme", "dark");
  expect(r).toHaveTextContent("x");
});
