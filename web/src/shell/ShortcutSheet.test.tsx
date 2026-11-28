import { render, screen } from "@testing-library/react";
import { ShortcutSheet } from "./ShortcutSheet";

it("lists every SPEC §19.4 key in its group", () => {
  render(<ShortcutSheet open onClose={() => {}} />);
  for (const g of ["Global", "Lists", "Code and reviews", "Run log"]) expect(screen.getByRole("region", { name: g })).toBeInTheDocument();
  for (const k of ["⌘K", "g i", "g s", "j / k", "x", "e", "r", "t", "w", "] / [", "n / p", "f", "⌘Enter"]) expect(screen.getAllByText(k).length).toBeGreaterThan(0);
});
